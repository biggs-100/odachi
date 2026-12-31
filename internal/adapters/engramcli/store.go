// Package engramcli stores a project's odachi documents in Engram through its
// CLI. Engram owns the project memory; odachi reads and writes documents whose
// topic key starts with odachi/ so they stay distinguishable from the project's
// ordinary memories.
package engramcli

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// TopicPrefix marks odachi-owned file documents inside Engram's project
// memory. A memory without the prefix is never returned as a document.
const TopicPrefix = "odachi/file/"

// chunkMarker starts the manifest content of a document that was split across
// several observations because one CLI argument is bounded (Windows stops near
// 32 KB). Chunk topic keys are "<topic>#part-0001" and so on.
const (
	chunkMarker   = "odachi-doc-chunks/v1\n"
	chunkSuffix   = "#part-"
	maxChunkBytes = 11900
	docMarker     = "odachi-doc/v1:"
)

// Document is one project document read back from Engram.
type Document struct {
	Topic   string
	Title   string
	Type    string
	Content string
}

// Runner executes one engram invocation in dir. It is a port so tests can pin
// the command shape without touching a real Engram store.
type Runner interface {
	Run(dir string, args ...string) ([]byte, error)
}

// ExecRunner runs the real engram binary, located through ODACHI_ENGRAM_BIN or
// PATH. Its stderr is folded into the error so a caller can show the reason.
type ExecRunner struct {
	// Binary overrides the command name; empty means ODACHI_ENGRAM_BIN, then
	// "engram".
	Binary string
}

func (r ExecRunner) Run(dir string, args ...string) ([]byte, error) {
	bin := r.Binary
	if bin == "" {
		bin = os.Getenv("ODACHI_ENGRAM_BIN")
	}
	if bin == "" {
		bin = "engram"
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if detail := strings.TrimSpace(string(exitErr.Stderr)); detail != "" {
				return nil, fmt.Errorf("engram: %s", detail)
			}
		}
		return nil, fmt.Errorf("engram: %w", err)
	}
	return out, nil
}

// Store reads and writes one Engram project's odachi documents.
type Store struct {
	Project string
	Dir     string
	Runner  Runner
}

func (s Store) runner() Runner {
	if s.Runner != nil {
		return s.Runner
	}
	return ExecRunner{}
}

func (s Store) validate(operation string) error {
	if strings.TrimSpace(s.Project) == "" {
		return fmt.Errorf("engram %s needs a project name: set the project scope before using the store", operation)
	}
	return nil
}

// Save writes topic's content under the project, upserting the same topic. A
// document that does not fit one argument is stored as bounded chunks and a
// manifest under the base topic, so a rerun replaces it cleanly.
func (s Store) Save(topic, title, kind, content string) error {
	if !strings.HasPrefix(topic, TopicPrefix) {
		return fmt.Errorf("engram document topic %q must start with %q: odachi documents live under their own prefix", topic, TopicPrefix)
	}
	if err := s.validate("save"); err != nil {
		return err
	}
	if len(content) <= maxChunkBytes {
		return s.saveOne(topic, title, kind, content)
	}

	chunks := splitChunks(content, maxChunkBytes)
	for i, chunk := range chunks {
		partTopic := fmt.Sprintf("%s%s%04d", topic, chunkSuffix, i+1)
		if err := s.saveOne(partTopic, title, kind, chunk); err != nil {
			return err
		}
	}
	sum := sha256.Sum256([]byte(content))
	manifest, err := json.Marshal(struct {
		Parts  int    `json:"parts"`
		SHA256 string `json:"sha256"`
	}{Parts: len(chunks), SHA256: hex.EncodeToString(sum[:])})
	if err != nil {
		return fmt.Errorf("could not encode the chunk manifest of %s: %w", topic, err)
	}
	return s.saveOne(topic, title, kind, chunkMarker+string(manifest)+"\n")
}

func (s Store) saveOne(topic, title, kind, content string) error {
	args := []string{
		"save", title, encodeDoc(content),
		"--project", s.Project,
		"--scope", "project",
		"--type", kind,
		"--topic", topic,
	}
	if _, err := s.runner().Run(s.Dir, args...); err != nil {
		return fmt.Errorf("could not save %s to engram: %w", topic, err)
	}
	return nil
}

// Documents returns every odachi/ document of the project, sorted by topic,
// with chunked documents joined back into their full content.
func (s Store) Documents() ([]Document, error) {
	if err := s.validate("export"); err != nil {
		return nil, err
	}
	exportPath, err := exportFile()
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(exportPath) }()

	if _, err := s.runner().Run(s.Dir, "export", exportPath, "--project", s.Project); err != nil {
		return nil, fmt.Errorf("could not export engram project %q: %w", s.Project, err)
	}
	raw, err := os.ReadFile(exportPath)
	if err != nil {
		return nil, fmt.Errorf("could not read the engram export of %q: %w", s.Project, err)
	}
	var exported struct {
		Observations []struct {
			Title   string `json:"title"`
			Type    string `json:"type"`
			Content string `json:"content"`
			Project string `json:"project"`
			Topic   string `json:"topic_key"`
		} `json:"observations"`
	}
	if err := json.Unmarshal(raw, &exported); err != nil {
		return nil, fmt.Errorf("could not decode the engram export of %q: %w", s.Project, err)
	}

	base := map[string]document{}
	chunks := map[string]map[int]string{}
	for _, obs := range exported.Observations {
		if !strings.EqualFold(obs.Project, s.Project) || !strings.HasPrefix(obs.Topic, TopicPrefix) {
			continue
		}
		if baseTopic, part, ok := splitChunkTopic(obs.Topic); ok {
			if chunks[baseTopic] == nil {
				chunks[baseTopic] = map[int]string{}
			}
			decoded, err := decodeDoc(obs.Content)
			if err != nil {
				return nil, fmt.Errorf("engram chunk %s is unreadable: %w", obs.Topic, err)
			}
			chunks[baseTopic][part] = decoded
			continue
		}
		decoded, err := decodeDoc(obs.Content)
		if err != nil {
			return nil, fmt.Errorf("engram document %s is unreadable: %w", obs.Topic, err)
		}
		base[obs.Topic] = document{Title: obs.Title, Type: obs.Type, Content: decoded}
	}

	docs := make([]Document, 0, len(base))
	for topic, doc := range base {
		content := doc.Content
		if strings.HasPrefix(content, chunkMarker) {
			joined, err := joinChunks(topic, content, chunks[topic])
			if err != nil {
				return nil, err
			}
			content = joined
		}
		docs = append(docs, Document{Topic: topic, Title: doc.Title, Type: doc.Type, Content: content})
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].Topic < docs[j].Topic })
	return docs, nil
}

// Get returns one document by its base topic and whether it exists.
func (s Store) Get(topic string) (Document, bool, error) {
	docs, err := s.Documents()
	if err != nil {
		return Document{}, false, err
	}
	for _, doc := range docs {
		if doc.Topic == topic {
			return doc, true, nil
		}
	}
	return Document{}, false, nil
}

type document struct {
	Title   string
	Type    string
	Content string
}

// encodeDoc wraps bytes in an envelope so Engram's whitespace trimming on save
// cannot drop a file's leading or trailing newline, and decodeDoc reverses it.
func encodeDoc(content string) string {
	return docMarker + base64.StdEncoding.EncodeToString([]byte(content))
}

func decodeDoc(stored string) (string, error) {
	if !strings.HasPrefix(stored, docMarker) {
		return "", fmt.Errorf("missing %q envelope", docMarker)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, docMarker))
	if err != nil {
		return "", fmt.Errorf("bad base64 payload: %w", err)
	}
	return string(raw), nil
}

func exportFile() (string, error) {
	file, err := os.CreateTemp("", "odachi-engram-export-*.json")
	if err != nil {
		return "", fmt.Errorf("could not prepare the engram export file: %w", err)
	}
	name := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(name)
		return "", fmt.Errorf("could not prepare the engram export file: %w", err)
	}
	return name, nil
}

func joinChunks(topic, content string, parts map[int]string) (string, error) {
	var manifest struct {
		Parts  int    `json:"parts"`
		SHA256 string `json:"sha256"`
	}
	raw := strings.TrimSpace(strings.TrimPrefix(content, chunkMarker))
	if err := json.Unmarshal([]byte(raw), &manifest); err != nil || manifest.Parts < 1 {
		return "", fmt.Errorf("engram document %s has an unreadable chunk manifest: %v", topic, err)
	}
	var joined strings.Builder
	for i := 1; i <= manifest.Parts; i++ {
		part, ok := parts[i]
		if !ok {
			return "", fmt.Errorf("engram document %s is missing chunk %d of %d: save it again", topic, i, manifest.Parts)
		}
		joined.WriteString(part)
	}
	if manifest.SHA256 != "" {
		sum := sha256.Sum256([]byte(joined.String()))
		if hex.EncodeToString(sum[:]) != manifest.SHA256 {
			return "", fmt.Errorf("engram document %s failed its checksum: the stored chunks do not match the manifest", topic)
		}
	}
	return joined.String(), nil
}

func splitChunkTopic(topic string) (string, int, bool) {
	index := strings.LastIndex(topic, chunkSuffix)
	if index < 0 {
		return "", 0, false
	}
	part, err := strconv.Atoi(topic[index+len(chunkSuffix):])
	if err != nil || part < 1 {
		return "", 0, false
	}
	return topic[:index], part, true
}

// splitChunks cuts content into UTF-8 strings of at most max bytes each,
// without splitting a rune across two chunks.
func splitChunks(content string, max int) []string {
	var chunks []string
	for len(content) > 0 {
		cut := len(content)
		if cut > max {
			cut = max
			for cut > 0 && !utf8Boundary(content, cut) {
				cut--
			}
			if cut == 0 {
				cut = max
			}
		}
		chunks = append(chunks, content[:cut])
		content = content[cut:]
	}
	if len(chunks) == 0 {
		chunks = append(chunks, "")
	}
	return chunks
}

func utf8Boundary(text string, index int) bool {
	return index <= 0 || index >= len(text) || (text[index]&0xC0) != 0x80
}

// ProjectName derives the Engram project name from a git remote the way Engram
// does: lowercase repository name without the .git suffix, falling back to the
// folder name when the repository has no remote.
func ProjectName(remote, dir string) string {
	name := strings.TrimSpace(remote)
	if name != "" {
		name = strings.TrimRight(strings.ReplaceAll(name, "\\", "/"), "/")
		if i := strings.LastIndexAny(name, "/:"); i >= 0 {
			name = name[i+1:]
		}
	}
	if name == "" {
		name = filepath.Base(filepath.Clean(dir))
	}
	if strings.HasSuffix(strings.ToLower(name), ".git") {
		name = name[:len(name)-4]
	}
	return strings.ToLower(strings.TrimSpace(name))
}

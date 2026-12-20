package review

import (
	"fmt"
	"path/filepath"

	domain "github.com/biggs-100/odachi/internal/domain/review"
)

// The layered ports are optional on purpose: the mode and wizard writers keep
// the narrow ports they always had, and only a files adapter that knows where
// the machine's file and the clone's store live -the CLI's- turns the reads
// into a resolution. A caller with neither keeps the old whole-file answer,
// because its port never promised the layers (0495).
type partialCodec interface {
	DecodePartial(data []byte) (domain.PartialConfig, error)
	DecodeGlobal(data []byte) (domain.PartialConfig, error)
	DecodeCloneOverride(data []byte) (bool, error)
	RenderPartial(partial domain.PartialConfig, global bool) ([]byte, error)
	RenderGlobal(partial domain.PartialConfig) ([]byte, error)
	RenderCloneOverride(mode string) ([]byte, error)
}

type layerFiles interface {
	GlobalReviewPath() (string, error)
	CloneReviewPath(dir string) (string, error)
}

// ResolvedConfig is the effective configuration with the layer each group
// came from: what a run obeys, and the provenance a later step prints beside
// it. Config and Enabled are this answer minus the provenance.
func ResolvedConfig(dir string, files ModeFiles, codec ModeCodec) (domain.ResolvedConfig, error) {
	if dir == "" {
		dir = "."
	}
	layers, hasCodec := codec.(partialCodec)
	paths, hasFiles := files.(layerFiles)
	if !hasCodec || !hasFiles {
		return legacyResolved(dir, files, codec)
	}

	project, err := readPartialLayer(dir, files, layers)
	if err != nil {
		return domain.ResolvedConfig{}, err
	}

	global, err := readGlobalLayer(files, layers)
	if err != nil {
		return domain.ResolvedConfig{}, err
	}

	cloneOff, err := readCloneOverride(dir, files, paths, layers)
	if err != nil {
		return domain.ResolvedConfig{}, err
	}

	return domain.ResolveLayers(cloneOff, global, project), nil
}

// legacyResolved is the pre-layer answer for a port that never promised the
// layers: the project file whole, a missing file off. It exists so a caller
// built on the narrow ports keeps the behavior it was written against, and
// the CLI's adapters -which implement the layered ports- never take it.
func legacyResolved(dir string, files ModeFiles, codec ModeCodec) (domain.ResolvedConfig, error) {
	path := filepath.Join(dir, filepath.FromSlash(domain.ModePath))
	config, exists, err := readConfig(path, files, codec)
	if err != nil {
		return domain.ResolvedConfig{}, err
	}
	source := domain.SourceProject
	if !exists {
		source = domain.SourceDefault
	}
	return domain.ResolvedConfig{
		Config: config,
		Sources: domain.Sources{
			Mode:         source,
			Lenses:       lensSources(config.Lenses, source),
			Verify:       modelSource(config.Verify, source),
			Reviewer:     modelSource(config.Reviewer, source),
			Subagents:    lensSources(config.Subagents, source),
			MaxPromptKB:  source,
			LensTimeout:  source,
			CheckTimeout: source,
		},
	}, nil
}

func lensSources(models map[string]string, source domain.Source) map[string]domain.Source {
	if len(models) == 0 {
		return nil
	}
	out := make(map[string]domain.Source, len(models))
	for name := range models {
		out[name] = source
	}
	return out
}

func modelSource(value string, source domain.Source) domain.Source {
	if value == "" {
		return domain.SourceDefault
	}
	return source
}

// readPartialLayer reads the project's layer as declared. A missing file is
// a silent layer -zero values, the shipped retention- because resolution,
// not this reader, decides what silence means. A file that exists is judged
// whole: a broken project file blocks with its path, never as silence.
func readPartialLayer(dir string, files ModeFiles, codec partialCodec) (domain.PartialConfig, error) {
	path := filepath.Join(dir, filepath.FromSlash(domain.ModePath))
	exists, err := files.Exists(path)
	if err != nil {
		return domain.PartialConfig{}, fmt.Errorf("could not check %s: %w", domain.ModePath, err)
	}
	if !exists {
		return domain.PartialConfig{KeepVerdicts: domain.DefaultKeepVerdicts}, nil
	}
	data, err := files.Read(path)
	if err != nil {
		return domain.PartialConfig{}, fmt.Errorf("could not read %s: %w", domain.ModePath, err)
	}
	partial, err := codec.DecodePartial(data)
	if err != nil {
		// The remedy cures THIS layer: the mode writer writes the machine
		// global now, so presenting it as the cure for a corrupt project
		// file would loop -the next resolution blocks again.
		return domain.PartialConfig{}, fmt.Errorf("%s: %w; fix the file or remove it and run the command again", domain.ModePath, err)
	}
	return partial, nil
}

// readGlobalLayer reads the machine's file when it exists. A file that does
// not parse, or parses invalid, blocks naming its path: falling back to the
// project's values in silence would judge with a policy nobody wrote (0495).
func readGlobalLayer(files ModeFiles, codec partialCodec) (domain.PartialConfig, error) {
	paths, ok := files.(layerFiles)
	if !ok {
		return domain.PartialConfig{}, fmt.Errorf("the global review file cannot be located through this files adapter")
	}
	path, err := paths.GlobalReviewPath()
	if err != nil {
		return domain.PartialConfig{}, err
	}
	exists, err := files.Exists(path)
	if err != nil {
		return domain.PartialConfig{}, fmt.Errorf("could not check %s: %w", path, err)
	}
	if !exists {
		return domain.PartialConfig{}, nil
	}
	data, err := files.Read(path)
	if err != nil {
		return domain.PartialConfig{}, fmt.Errorf("could not read %s: %w", path, err)
	}
	partial, err := codec.DecodeGlobal(data)
	if err != nil {
		return domain.PartialConfig{}, fmt.Errorf("%s: %w; fix the global review file and run the command again", path, err)
	}
	return partial, nil
}

// readGlobalForWrite is the writer's read of the machine file: a file that
// cannot be decoded refuses naming its path and the two exits -fix it or
// remove it- because overwriting it blind would destroy keys this write
// never meant to touch (0495).
func readGlobalForWrite(files ModeFiles, codec partialCodec, path string) (domain.PartialConfig, bool, error) {
	exists, err := files.Exists(path)
	if err != nil {
		return domain.PartialConfig{}, false, fmt.Errorf("could not check %s: %w", path, err)
	}
	if !exists {
		return domain.PartialConfig{}, false, nil
	}
	data, err := files.Read(path)
	if err != nil {
		return domain.PartialConfig{}, true, fmt.Errorf("could not read %s: %w", path, err)
	}
	partial, err := codec.DecodeGlobal(data)
	if err != nil {
		return domain.PartialConfig{}, true, fmt.Errorf("%s: %w; fix the file or remove it and run the command again", path, err)
	}
	return partial, true, nil
}

// readCloneOverride reads this clone's off, when the clone has a store to
// hold it. No store and no file both decide nothing; a file that says on is
// refused by the codec naming the global exit.
func readCloneOverride(dir string, files ModeFiles, paths layerFiles, codec partialCodec) (bool, error) {
	path, err := paths.CloneReviewPath(dir)
	if err != nil {
		return false, err
	}
	if path == "" {
		return false, nil
	}
	exists, err := files.Exists(path)
	if err != nil {
		return false, fmt.Errorf("could not check %s: %w", path, err)
	}
	if !exists {
		return false, nil
	}
	data, err := files.Read(path)
	if err != nil {
		return false, fmt.Errorf("could not read %s: %w", path, err)
	}
	off, err := codec.DecodeCloneOverride(data)
	if err != nil {
		// The refusal names where the rejected content belongs: a clone
		// override that tries to fix models (or turn review on) is told
		// the resolved global file path, the one exit that can hold them
		// (0495). One refusal, one exit, no silent inheritance.
		if globalPath, gerr := paths.GlobalReviewPath(); gerr == nil && globalPath != "" {
			return false, fmt.Errorf("%s: %w; models and the mode are set in the global review file %s (odachi review mode on|off writes it there, or remove the clone override)", path, err, globalPath)
		}
		return false, fmt.Errorf("%s: %w", path, err)
	}
	return off, nil
}

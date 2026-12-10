package designserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	domain "github.com/biggs-100/odachi/internal/domain/design"
)

// maxMatchBody bounds one measurement: three short strings, nothing else.
const maxMatchBody = 4 << 10

// colorMatch is one colour answer: the token that owns the measured value, or
// the nearest token when none owns it exactly.
type colorMatch struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Source string `json:"source"`
	Match  string `json:"match"`
}

// fontMatch is one typography answer: the captured family the element uses.
type fontMatch struct {
	Family string `json:"family"`
	Source string `json:"source"`
}

// matchReport is what the inspector panel shows for a measured element.
type matchReport struct {
	Color      *colorMatch `json:"color"`
	Background *colorMatch `json:"background"`
	FontFamily *fontMatch  `json:"fontFamily"`
}

// systemMatch answers a measurement with the tokens that own its values. The
// route takes the same doors as the other POSTs: own origin, JSON only, its
// declared body cap, and exactly one JSON value.
func (s *Server) systemMatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST"})
		return
	}
	if !s.ownPage(w, r) || !s.jsonOnly(w, r) || !bodyWithin(w, r, maxMatchBody) {
		return
	}

	var in struct {
		Color      string `json:"color"`
		Background string `json:"background"`
		FontFamily string `json:"fontFamily"`
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		if bodyTooLarge(err) {
			writeTooLarge(w, maxMatchBody)
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the measurement is not JSON: " + err.Error()})
		return
	}
	if !oneValue(w, dec, maxMatchBody) {
		return
	}

	tokens, fonts, err := s.readSystem()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	report := matchReport{
		Color:      matchColor(in.Color, tokens),
		Background: matchColor(in.Background, tokens),
		FontFamily: matchFont(in.FontFamily, fonts),
	}
	writeJSON(w, http.StatusOK, report)
}

// readSystem parses design/system.md fresh each time: the file is small, and
// a sync between inspections must be seen without restarting the canvas. A
// missing system is empty (a state the canvas works in); an unreadable one
// is an error the handler answers, never a silent no-match.
func (s *Server) readSystem() ([]systemToken, []systemFont, error) {
	raw, err := readFileCapped(filepath.Join(s.opts.Dir, filepath.FromSlash(domain.Dir), "system.md"), maxSystemBytes)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	tokens, fonts := parseSystemTokens(raw)
	return tokens, fonts, nil
}

// readFileCapped reads one file only when it fits under limit; past the cap
// (or missing) it errors, and the caller answers by treating the system as
// absent — never by parsing a truncated table.
func readFileCapped(path string, limit int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > limit {
		return nil, errPastCap
	}
	return os.ReadFile(path)
}

var errPastCap = errors.New("past the size cap")

// matchColor names the token owning a measured colour: exact when a token
// holds the same RGB, otherwise the nearest token by weighted distance —
// weighted because the eye does not weigh a changed green like a changed
// blue. A measurement that is not a colour matches nothing.
func matchColor(measured string, tokens []systemToken) *colorMatch {
	target, ok := parseColor(measured)
	if !ok {
		return nil
	}
	var best *colorMatch
	bestDistance := 0.0
	for _, token := range tokens {
		value, ok := parseColor(token.Value)
		if !ok {
			continue
		}
		candidate := colorMatch{Name: token.Name, Value: token.Value, Source: token.Source}
		if value == target {
			candidate.Match = "exact"
			return &candidate
		}
		if distance := colorDistance(target, value); best == nil || distance < bestDistance {
			candidate.Match = "nearest"
			best = &candidate
			bestDistance = distance
		}
	}
	return best
}

// matchFont names the captured stack an element uses. Sync captures the
// font-family declaration whole (`Inter, system-ui`), and getComputedStyle
// reports the element's stack whole, so the comparison is stack against
// stack, case-insensitively, quotes stripped.
func matchFont(measured string, fonts []systemFont) *fontMatch {
	if measured == "" {
		return nil
	}
	want := normalizeStack(measured)
	if want == "" {
		return nil
	}
	for _, font := range fonts {
		if normalizeStack(font.Family) == want {
			return &fontMatch{Family: font.Family, Source: font.Source}
		}
	}
	return nil
}

func normalizeStack(stack string) string {
	parts := []string{}
	for _, part := range strings.Split(stack, ",") {
		part = strings.Trim(strings.TrimSpace(part), `"'`)
		if part != "" {
			parts = append(parts, strings.ToLower(part))
		}
	}
	return strings.Join(parts, ", ")
}

// rgb is one parsed CSS colour with its alpha in thousandths: a translucent
// measurement is not the opaque token it resembles, and exact means the
// value is the token's — alpha included.
type rgb struct {
	r, g, b int
	alpha   int // 0..1000; 1000 is opaque
}

// parseColor reads the colour forms CSS and token sources actually carry:
// #rgb, #rrggbb, rgb()/rgba(), hsl()/hsla() and oklch(). Sync captures the
// last two verbatim into the Colors table, so the matcher converts them
// instead of skipping the token. Anything else — a keyword, lab, a var()
// reference — is not measured colour and matches nothing rather than guessing.
func parseColor(value string) (rgb, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	if strings.HasPrefix(value, "#") {
		hex := value[1:]
		switch len(hex) {
		case 3:
			n, err := strconv.ParseUint(string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]}), 16, 32)
			if err != nil {
				return rgb{}, false
			}
			return rgb{r: int(n >> 16 & 0xff), g: int(n >> 8 & 0xff), b: int(n & 0xff), alpha: 1000}, true
		case 6:
			n, err := strconv.ParseUint(hex, 16, 32)
			if err != nil {
				return rgb{}, false
			}
			return rgb{r: int(n >> 16 & 0xff), g: int(n >> 8 & 0xff), b: int(n & 0xff), alpha: 1000}, true
		}
		return rgb{}, false
	}
	if strings.HasPrefix(value, "rgb") {
		open := strings.Index(value, "(")
		closeIdx := strings.LastIndex(value, ")")
		if open < 0 || closeIdx <= open {
			return rgb{}, false
		}
		inner := value[open+1 : closeIdx]
		inner = strings.ReplaceAll(inner, "/", " ")
		fields := strings.FieldsFunc(inner, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
		if len(fields) < 3 {
			return rgb{}, false
		}
		// A fourth channel is alpha: rgba(0, 0, 0, 0) is the measurement a
		// browser returns for an element with no colour of its own, and
		// reading it as black would hand it a token it does not hold.
		alpha := 1000
		if len(fields) > 3 {
			raw := fields[3]
			percent := strings.HasSuffix(raw, "%")
			parsed, err := strconv.ParseFloat(strings.TrimSuffix(raw, "%"), 64)
			if err != nil || parsed < 0 {
				return rgb{}, false
			}
			switch {
			case percent:
				alpha = int(parsed*10 + 0.5)
			case parsed <= 1:
				alpha = int(parsed*1000 + 0.5)
			default:
				return rgb{}, false
			}
			if alpha == 0 {
				return rgb{}, false
			}
		}
		channels := make([]int, 3)
		for i := range channels {
			n, err := strconv.Atoi(strings.TrimSpace(fields[i]))
			if err != nil {
				return rgb{}, false
			}
			channels[i] = n
		}
		return rgb{r: channels[0], g: channels[1], b: channels[2], alpha: alpha}, true
	}
	if strings.HasPrefix(value, "hsl") {
		return parseHSL(value)
	}
	if strings.HasPrefix(value, "oklch") {
		return parseOKLCH(value)
	}
	return rgb{}, false
}

// parseHSL converts hsl()/hsla() (comma or modern space syntax) to RGB by the
// CSS chroma construction. A hue turns modulo 360 (negative hues wrap); a
// missing or unparsable channel refuses rather than guessing.
func parseHSL(value string) (rgb, bool) {
	fields, alpha, ok := colorFields(value)
	if !ok || len(fields) < 3 {
		return rgb{}, false
	}
	hue, err := hueDegrees(fields[0])
	if err != nil {
		return rgb{}, false
	}
	sat, err := percentOf(fields[1])
	if err != nil {
		return rgb{}, false
	}
	light, err := percentOf(fields[2])
	if err != nil {
		return rgb{}, false
	}
	hue = math.Mod(math.Mod(hue, 360)+360, 360)
	chroma := (1 - math.Abs(2*light-1)) * sat
	x := chroma * (1 - math.Abs(math.Mod(hue/60, 2)-1))
	m := light - chroma/2
	var r, g, b float64
	switch {
	case hue < 60:
		r, g, b = chroma, x, 0
	case hue < 120:
		r, g, b = x, chroma, 0
	case hue < 180:
		r, g, b = 0, chroma, x
	case hue < 240:
		r, g, b = 0, x, chroma
	case hue < 300:
		r, g, b = x, 0, chroma
	default:
		r, g, b = chroma, 0, x
	}
	return rgb{r: clamp255((r + m) * 255), g: clamp255((g + m) * 255), b: clamp255((b + m) * 255), alpha: alpha}, true
}

// parseOKLCH converts oklch(L C H [/ A]) to sRGB by the CSS Color 4 matrix:
// lightness/chroma/hue to LMS (cube roots), LMS to linear sRGB, gamma to
// sRGB, clamped to the gamut. Values sync captured are usually inside gamut;
// clamping keeps the answer a colour instead of refusing the token.
func parseOKLCH(value string) (rgb, bool) {
	fields, alpha, ok := colorFields(value)
	if !ok || len(fields) < 3 {
		return rgb{}, false
	}
	l, err := unitOf(fields[0])
	if err != nil {
		return rgb{}, false
	}
	// Chroma may be a percentage (100% = 0.4 in oklch), like lightness.
	c, err := chromaOf(fields[1])
	if err != nil {
		return rgb{}, false
	}
	hue, err := hueDegrees(fields[2])
	if err != nil {
		return rgb{}, false
	}
	rad := hue * math.Pi / 180
	a := c * math.Cos(rad)
	b := c * math.Sin(rad)
	// The direct LMS form (Ottosson):
	l_ := l + 0.3963377774*a + 0.2158037573*b
	m_ := l - 0.1055613458*a - 0.0638541728*b
	s_ := l - 0.0894841775*a - 1.2914855480*b
	lc, mc, sc := l_*l_*l_, m_*m_*m_, s_*s_*s_
	linR := +4.0767416621*lc - 3.3077115913*mc + 0.2309699292*sc
	linG := -1.2684380046*lc + 2.6097574011*mc - 0.3413193965*sc
	linB := -0.0041960863*lc - 0.7034186147*mc + 1.7076147010*sc
	return rgb{r: clamp255(gamma(linR) * 255), g: clamp255(gamma(linG) * 255), b: clamp255(gamma(linB) * 255), alpha: alpha}, true
}

func gamma(linear float64) float64 {
	if linear <= 0.0031308 {
		return 12.92 * linear
	}
	return 1.055*math.Pow(linear, 1.0/2.4) - 0.055
}

func clamp255(v float64) int {
	n := int(v + 0.5)
	if n < 0 {
		return 0
	}
	if n > 255 {
		return 255
	}
	return n
}

// colorFields splits a colour function's channels (comma or space syntax,
// slash alpha) and converts the alpha the same way rgb() does: absent is
// opaque, zero refuses the colour (a measurement with no colour of its own),
// a fraction scales to thousandths.
func colorFields(value string) ([]string, int, bool) {
	open := strings.Index(value, "(")
	closeIdx := strings.LastIndex(value, ")")
	if open < 0 || closeIdx <= open {
		return nil, 0, false
	}
	inner := value[open+1 : closeIdx]
	inner = strings.ReplaceAll(inner, "/", " ")
	fields := strings.FieldsFunc(inner, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
	alpha := 1000
	if len(fields) > 3 {
		if len(fields) > 4 {
			return nil, 0, false
		}
		raw := fields[3]
		percent := strings.HasSuffix(raw, "%")
		parsed, err := strconv.ParseFloat(strings.TrimSuffix(raw, "%"), 64)
		if err != nil || parsed < 0 {
			return nil, 0, false
		}
		switch {
		case percent:
			alpha = int(parsed*10 + 0.5)
		case parsed <= 1:
			alpha = int(parsed*1000 + 0.5)
		default:
			return nil, 0, false
		}
		if alpha == 0 {
			return nil, 0, false
		}
		fields = fields[:3]
	}
	return fields, alpha, true
}

func percentOf(field string) (float64, error) {
	if !strings.HasSuffix(field, "%") {
		return 0, fmt.Errorf("expected a percentage")
	}
	v, err := strconv.ParseFloat(strings.TrimSuffix(field, "%"), 64)
	return v / 100, err
}

// chromaOf reads an oklch chroma: a plain number, or a percentage where
// 100% is the maximum chroma 0.4.
func chromaOf(field string) (float64, error) {
	if strings.HasSuffix(field, "%") {
		v, err := strconv.ParseFloat(strings.TrimSuffix(field, "%"), 64)
		return v / 100 * 0.4, err
	}
	return strconv.ParseFloat(field, 64)
}

// hueDegrees reads a CSS hue in any of its units: deg, grad (400 turns),
// rad, or turn (1 turn = 360deg); a bare number is degrees.
func hueDegrees(field string) (float64, error) {
	switch {
	case strings.HasSuffix(field, "grad"):
		v, err := strconv.ParseFloat(strings.TrimSuffix(field, "grad"), 64)
		return v * 360 / 400, err
	case strings.HasSuffix(field, "rad"):
		v, err := strconv.ParseFloat(strings.TrimSuffix(field, "rad"), 64)
		return v * 180 / math.Pi, err
	case strings.HasSuffix(field, "turn"):
		v, err := strconv.ParseFloat(strings.TrimSuffix(field, "turn"), 64)
		return v * 360, err
	default:
		return strconv.ParseFloat(strings.TrimSuffix(field, "deg"), 64)
	}
}

func unitOf(field string) (float64, error) {
	if strings.HasSuffix(field, "%") {
		v, err := strconv.ParseFloat(strings.TrimSuffix(field, "%"), 64)
		return v / 100, err
	}
	return strconv.ParseFloat(field, 64)
}

// colorDistance is the low-cost approximation the eye suggests: red-mean
// weighted squared distance, so the same numeric step counts differently per
// channel instead of equally, plus the alpha difference weighted like the
// green channel (the eye weighs it most). A translucent token of the same
// RGB is therefore never the nearest to an opaque measurement over its
// opaque twin.
func colorDistance(a, b rgb) float64 {
	rMean := float64(a.r+b.r) / 2
	dr := float64(a.r - b.r)
	dg := float64(a.g - b.g)
	db := float64(a.b - b.b)
	da := float64(a.alpha-b.alpha) / 1000 * 255
	return (2+rMean/256)*dr*dr + 4*dg*dg + (2+(255-rMean)/256)*db*db + 4*da*da
}

package ytdlp

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var safeFormatIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)

// ValidateURL ensures the input is a valid http(s) URL.
func ValidateURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return errors.New("url is required")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url must use http or https")
	}
	if u.Host == "" {
		return errors.New("url must include a host")
	}
	return nil
}

// ValidateFormatID ensures a yt-dlp format id cannot inject flags.
func ValidateFormatID(id string) error {
	if !safeFormatIDRe.MatchString(id) {
		return errors.New("invalid format id")
	}
	return nil
}

// SanitizeFilename produces a safe cross-platform filename without extension.
func SanitizeFilename(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	lastSpace := false
	for _, r := range strings.TrimSpace(name) {
		if unicode.IsControl(r) {
			continue
		}
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
		default:
			if unicode.IsSpace(r) {
				if !lastSpace {
					b.WriteByte(' ')
					lastSpace = true
				}
			} else {
				b.WriteRune(r)
				lastSpace = false
			}
		}
	}
	out := strings.Trim(strings.TrimSpace(b.String()), ".")
	if out == "" {
		return "download"
	}
	runes := []rune(out)
	if len(runes) > 120 {
		out = strings.TrimSpace(string(runes[:120]))
	}
	return out
}

func normalizeCodec(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	switch {
	case c == "" || c == "none":
		return ""
	case strings.HasPrefix(c, "avc1"), strings.HasPrefix(c, "h264"):
		return "h264"
	case strings.HasPrefix(c, "av01"), strings.HasPrefix(c, "av1"):
		return "av1"
	case strings.HasPrefix(c, "vp9"), strings.HasPrefix(c, "vp09"):
		return "vp9"
	case strings.HasPrefix(c, "hev1"), strings.HasPrefix(c, "hvc1"), strings.HasPrefix(c, "hevc"), strings.HasPrefix(c, "h265"):
		return "hevc"
	case strings.HasPrefix(c, "mp4a"), strings.HasPrefix(c, "aac"):
		return "aac"
	case strings.HasPrefix(c, "opus"):
		return "opus"
	case strings.HasPrefix(c, "mp3"):
		return "mp3"
	default:
		if dot := strings.IndexByte(c, '.'); dot > 0 {
			return c[:dot]
		}
		return c
	}
}

func codecDisplay(c string) string {
	switch c {
	case "h264":
		return "H.264"
	case "vp9":
		return "VP9"
	case "av1":
		return "AV1"
	case "hevc":
		return "HEVC"
	case "aac":
		return "AAC"
	case "opus":
		return "Opus"
	case "mp3":
		return "MP3"
	default:
		return strings.ToUpper(c)
	}
}

func formatSize(f RawFormat) int64 {
	if f.Filesize > 0 {
		return f.Filesize
	}
	return f.FilesizeApprox
}

func formatBitrate(f RawFormat) float64 {
	if f.VBR > 0 {
		return f.VBR
	}
	if f.TBR > 0 {
		return f.TBR
	}
	return f.ABR
}

// SelectFormats curates yt-dlp formats into clean remux-ready options.
// It prefers H.264 + AAC MP4 up to 1080p for broad compatibility, and also
// includes higher-resolution (VP9/AV1) options when available.
func SelectFormats(raw []RawFormat) []VideoOption {
	var bestAAC *RawFormat
	var bestAudio *RawFormat

	for i := range raw {
		f := &raw[i]
		vc := normalizeCodec(f.VCodec)
		ac := normalizeCodec(f.ACodec)
		if vc != "" || ac == "" {
			continue
		}
		if ac == "aac" {
			if bestAAC == nil || betterAudio(*f, *bestAAC) {
				bestAAC = f
			}
		}
		if bestAudio == nil || betterAudio(*f, *bestAudio) {
			bestAudio = f
		}
	}

	// Best compatible (H.264) stream per height, and best overall non-H.264 stream per height.
	compatByHeight := make(map[int]RawFormat)
	otherByHeight := make(map[int]RawFormat)
	progressive := make([]RawFormat, 0)

	for _, f := range raw {
		vc := normalizeCodec(f.VCodec)
		ac := normalizeCodec(f.ACodec)
		if vc == "" {
			// Skip audio-only and storyboard/image formats.
			continue
		}
		// Skip storyboard mhtml / image formats even if vcodec was odd.
		if f.Ext == "mhtml" || f.Height <= 0 {
			continue
		}

		// Progressive stream (contains both video and audio).
		if ac != "" {
			progressive = append(progressive, f)
		}

		// Only consider video-only streams when pairing with an audio stream.
		// If no separate audio exists, progressive streams will be used below.
		if ac == "" && bestAAC == nil && bestAudio == nil {
			continue
		}

		if vc == "h264" {
			if cur, ok := compatByHeight[f.Height]; !ok || betterVideo(f, cur) {
				compatByHeight[f.Height] = f
			}
		} else {
			if cur, ok := otherByHeight[f.Height]; !ok || betterVideo(f, cur) {
				otherByHeight[f.Height] = f
			}
		}
	}

	options := make([]VideoOption, 0)
	seenIDs := make(map[string]bool)

	addOption := func(vf RawFormat, af *RawFormat) {
		vc := normalizeCodec(vf.VCodec)
		ac := normalizeCodec(vf.ACodec)
		audioID := ""
		var size int64 = formatSize(vf)
		if ac == "" && af != nil {
			audioID = af.FormatID
			ac = normalizeCodec(af.ACodec)
			if s := formatSize(*af); s > 0 && size > 0 {
				size += s
			}
		}

		optID := vf.FormatID
		if audioID != "" {
			optID = vf.FormatID + "+" + audioID
		}
		if seenIDs[optID] {
			return
		}
		seenIDs[optID] = true

		compat := vc == "h264" && (ac == "aac" || ac == "")
		label := fmt.Sprintf("%dp", vf.Height)
		if vf.FPS >= 48 {
			label = fmt.Sprintf("%dp%.0f", vf.Height, vf.FPS)
		}
		if ac != "" {
			label = fmt.Sprintf("%s (%s + %s)", label, codecDisplay(vc), codecDisplay(ac))
		} else {
			label = fmt.Sprintf("%s (%s)", label, codecDisplay(vc))
		}

		options = append(options, VideoOption{
			ID:             optID,
			Label:          label,
			Height:         vf.Height,
			FPS:            vf.FPS,
			VideoFormatID:  vf.FormatID,
			AudioFormatID:  audioID,
			VideoCodec:     vc,
			AudioCodec:     ac,
			Compatible:     compat,
			FilesizeApprox: size,
		})
	}

	for _, vf := range compatByHeight {
		af := bestAAC
		if af == nil {
			af = bestAudio
		}
		addOption(vf, af)
	}

	for h, vf := range otherByHeight {
		// Include non-H.264 options for >1080p or heights where H.264 is unavailable.
		if _, hasCompat := compatByHeight[h]; hasCompat && h <= 1080 {
			continue
		}
		// Prefer AAC audio even with VP9/AV1 for broader MP4 player support; fall back to best audio.
		af := bestAAC
		if af == nil {
			af = bestAudio
		}
		addOption(vf, af)
	}

	// Fallback: if no separate video+audio options were built, use progressive streams.
	if len(options) == 0 {
		byHeight := make(map[int]RawFormat)
		for _, f := range progressive {
			if cur, ok := byHeight[f.Height]; !ok || betterVideo(f, cur) {
				byHeight[f.Height] = f
			}
		}
		for _, vf := range byHeight {
			addOption(vf, nil)
		}
	}

	// Fallback 2: some non-YouTube extractors omit vcodec/height on video formats.
	// If we still have no options, check if any non-audio-only, non-storyboard format exists.
	if len(options) == 0 {
		hasVideoCandidate := false
		for _, f := range raw {
			if f.Ext == "mhtml" {
				continue
			}
			v := strings.ToLower(strings.TrimSpace(f.VCodec))
			if v == "none" {
				continue
			}
			hasVideoCandidate = true
			break
		}
		if hasVideoCandidate {
			options = append(options, VideoOption{
				ID:            "best",
				Label:         "Best available",
				VideoFormatID: "best",
				VideoCodec:    "unknown",
				Compatible:    false,
				Recommended:   true,
			})
		}
	}

	// Sort by height descending, preferring compatible streams at the same height.
	sort.Slice(options, func(i, j int) bool {
		if options[i].Height != options[j].Height {
			return options[i].Height > options[j].Height
		}
		if options[i].Compatible != options[j].Compatible {
			return options[i].Compatible
		}
		return options[i].FPS > options[j].FPS
	})

	// Mark the best compatible option (up to 1080p) as recommended; if none, mark the first option.
	recIdx := -1
	for i, opt := range options {
		if opt.Compatible && opt.Height <= 1080 {
			recIdx = i
			break
		}
	}
	if recIdx == -1 && len(options) > 0 {
		recIdx = 0
	}
	if recIdx >= 0 {
		options[recIdx].Recommended = true
	}

	return options
}

func isDirectProtocol(proto string) bool {
	p := strings.ToLower(strings.TrimSpace(proto))
	return p == "" || p == "https" || p == "http"
}

func betterAudio(a, b RawFormat) bool {
	aDirect := isDirectProtocol(a.Protocol)
	bDirect := isDirectProtocol(b.Protocol)
	if aDirect != bDirect {
		return aDirect
	}
	if a.ABR != b.ABR {
		return a.ABR > b.ABR
	}
	return a.TBR > b.TBR
}

func betterVideo(a, b RawFormat) bool {
	// Prefer direct HTTP(S) downloads over segmented protocols (e.g. m3u8_native,
	// http_dash_segments) to avoid fragment temp files and inflated HLS bitrate estimates.
	aDirect := isDirectProtocol(a.Protocol)
	bDirect := isDirectProtocol(b.Protocol)
	if aDirect != bDirect {
		return aDirect
	}
	// Prefer mp4 container over webm/others for same resolution when remuxing to MP4.
	aMP4 := strings.EqualFold(a.Ext, "mp4")
	bMP4 := strings.EqualFold(b.Ext, "mp4")
	if aMP4 != bMP4 {
		return aMP4
	}
	// Prefer higher bitrate / fps.
	if a.FPS != b.FPS {
		return a.FPS > b.FPS
	}
	return formatBitrate(a) > formatBitrate(b)
}

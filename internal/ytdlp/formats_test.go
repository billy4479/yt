package ytdlp

import "testing"

func TestValidateURL(t *testing.T) {
	valid := []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"http://youtu.be/dQw4w9WgXcQ",
		"https://vimeo.com/123456",
	}
	for _, u := range valid {
		if err := ValidateURL(u); err != nil {
			t.Errorf("expected %q to be valid, got %v", u, err)
		}
	}

	invalid := []string{
		"",
		"   ",
		"-f 137",
		"file:///etc/passwd",
		"ftp://example.com/video.mp4",
		"https://",
	}
	for _, u := range invalid {
		if err := ValidateURL(u); err == nil {
			t.Errorf("expected %q to be invalid, got nil", u)
		}
	}
}

func TestValidateFormatID(t *testing.T) {
	for _, id := range []string{"137", "140", "251", "hls-1080", "137+140"} {
		if err := ValidateFormatID(id); err != nil {
			t.Errorf("expected %q to be valid, got %v", id, err)
		}
	}
	for _, id := range []string{"", "-o", "--exec", "137;rm", "137 140"} {
		if err := ValidateFormatID(id); err == nil {
			t.Errorf("expected %q to be invalid, got nil", id)
		}
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Normal Title", "Normal Title"},
		{"  My: Video / Part 1?  ", "My Video Part 1"},
		{"...", "download"},
		{"", "download"},
	}
	for _, tc := range tests {
		if got := SanitizeFilename(tc.in); got != tc.want {
			t.Errorf("SanitizeFilename(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSelectFormatsPrefersH264AACAndIncludesHighRes(t *testing.T) {
	raw := []RawFormat{
		{FormatID: "sb0", Ext: "mhtml", VCodec: "none", ACodec: "none"},
		{FormatID: "140", Ext: "m4a", VCodec: "none", ACodec: "mp4a.40.2", ABR: 128, Filesize: 2_000_000},
		{FormatID: "251", Ext: "webm", VCodec: "none", ACodec: "opus", ABR: 160, Filesize: 2_500_000},
		{FormatID: "136", Ext: "mp4", VCodec: "avc1.4d401f", ACodec: "none", Height: 720, FPS: 30, VBR: 1200, Filesize: 10_000_000},
		{FormatID: "137", Ext: "mp4", VCodec: "avc1.640028", ACodec: "none", Height: 1080, FPS: 30, VBR: 2500, Filesize: 20_000_000},
		{FormatID: "248", Ext: "webm", VCodec: "vp9", ACodec: "none", Height: 1080, FPS: 30, VBR: 2000, Filesize: 18_000_000},
		{FormatID: "313", Ext: "webm", VCodec: "vp9", ACodec: "none", Height: 2160, FPS: 30, VBR: 12000, Filesize: 80_000_000},
	}

	opts := SelectFormats(raw)
	if len(opts) != 3 {
		t.Fatalf("expected 3 curated options (2160p, 1080p, 720p), got %d: %+v", len(opts), opts)
	}

	// Sorted by height descending.
	if opts[0].Height != 2160 || opts[0].Compatible || opts[0].Recommended {
		t.Errorf("unexpected 2160p option: %+v", opts[0])
	}
	if opts[1].Height != 1080 || !opts[1].Compatible || !opts[1].Recommended {
		t.Errorf("expected 1080p H.264+AAC to be compatible and recommended: %+v", opts[1])
	}
	if opts[1].VideoFormatID != "137" || opts[1].AudioFormatID != "140" {
		t.Errorf("expected 137+140, got %s+%s", opts[1].VideoFormatID, opts[1].AudioFormatID)
	}
	if opts[1].FilesizeApprox != 22_000_000 {
		t.Errorf("expected combined filesize 22000000, got %d", opts[1].FilesizeApprox)
	}
	if opts[2].Height != 720 || !opts[2].Compatible {
		t.Errorf("unexpected 720p option: %+v", opts[2])
	}
}

func TestSelectFormatsProgressiveFallback(t *testing.T) {
	raw := []RawFormat{
		{FormatID: "22", Ext: "mp4", VCodec: "avc1.64001F", ACodec: "mp4a.40.2", Height: 720, FPS: 30},
	}
	opts := SelectFormats(raw)
	if len(opts) != 1 {
		t.Fatalf("expected 1 option, got %d", len(opts))
	}
	if opts[0].AudioFormatID != "" || !opts[0].Compatible || !opts[0].Recommended {
		t.Errorf("unexpected progressive option: %+v", opts[0])
	}
}

func TestSelectFormatsUnknownCodecFallback(t *testing.T) {
	raw := []RawFormat{
		{FormatID: "hls-0", Ext: "mp4", VCodec: "", ACodec: "", Height: 0},
	}
	opts := SelectFormats(raw)
	if len(opts) != 1 {
		t.Fatalf("expected 1 fallback option, got %d", len(opts))
	}
	if opts[0].VideoFormatID != "best" || !opts[0].Recommended {
		t.Errorf("unexpected fallback option: %+v", opts[0])
	}
}

func TestSelectFormatsAudioOnlyReturnsEmpty(t *testing.T) {
	raw := []RawFormat{
		{FormatID: "mp3_128", Ext: "mp3", VCodec: "none", ACodec: "mp3", ABR: 128},
	}
	opts := SelectFormats(raw)
	if len(opts) != 0 {
		t.Fatalf("expected 0 video options for audio-only extractor, got %d", len(opts))
	}
}

func TestSelectFormatsPrefersDirectHTTPSOverHLS(t *testing.T) {
	raw := []RawFormat{
		{FormatID: "234", Ext: "mp4", Protocol: "m3u8_native", VCodec: "none", ACodec: "mp4a.40.2", ABR: 192},
		{FormatID: "140", Ext: "m4a", Protocol: "https", VCodec: "none", ACodec: "mp4a.40.2", ABR: 128, Filesize: 2_000_000},
		{FormatID: "230", Ext: "mp4", Protocol: "m3u8_native", VCodec: "avc1.4D4015", ACodec: "none", Height: 272, FPS: 25, VBR: 448, TBR: 448},
		{FormatID: "134", Ext: "mp4", Protocol: "https", VCodec: "avc1.4D4015", ACodec: "none", Height: 272, FPS: 25, VBR: 179, TBR: 179, Filesize: 3_000_000},
	}

	opts := SelectFormats(raw)
	if len(opts) != 1 {
		t.Fatalf("expected 1 option, got %d: %+v", len(opts), opts)
	}
	if opts[0].VideoFormatID != "134" || opts[0].AudioFormatID != "140" {
		t.Errorf("expected direct https formats 134+140, got %s+%s", opts[0].VideoFormatID, opts[0].AudioFormatID)
	}
}

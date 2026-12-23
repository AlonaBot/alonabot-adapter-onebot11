package client

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/AlonaBot/alonabot-adapter-onebot11/internal/protocol"
)

func TestInlineMediaRoundTrip(t *testing.T) {
	media := &InlineMedia{}
	defer func() { _ = media.Close() }()
	content := bytes.Repeat([]byte{0xff, 0xef, 0x01}, 700_000)
	encoded := base64.StdEncoding.EncodeToString(content)
	text := `"file":"base64://keep"`
	quoted, _ := json.Marshal(text)
	raw := `[{"type":"image","data":{"file":"base64:\/\/` + string(bytes.ReplaceAll([]byte(encoded), []byte("/"), []byte(`\/`))) + `"}},{"type":"text","data":{"text":` + string(quoted) + `}}]`

	replaced, err := media.Extract([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	var segments []struct{ Data map[string]string }
	if err := json.Unmarshal(replaced, &segments); err != nil || len(replaced) > 300 {
		t.Fatalf("replaced payload is %d bytes: %v", len(replaced), err)
	}
	if segments[1].Data["text"] != text {
		t.Fatalf("text changed to %q", segments[1].Data["text"])
	}
	token := segments[0].Data["file"]
	var got []byte
	for eof := false; !eof; {
		var chunk []byte
		chunk, _, eof, err = media.Read(token, uint64(len(got)), MediaChunkBytes)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, chunk...)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("read %d bytes, want %d", len(got), len(content))
	}
	if _, _, _, err := media.Read(protocol.InlineTokenPrefix+"../../etc/passwd", 0, 1); err == nil {
		t.Fatal("read outside the media directory")
	}
}

package transport

import (
	"encoding/json"
	"testing"
)

// TestSynchronousData 区分明确的 null、缺失字段与异步回执。
func TestSynchronousData(t *testing.T) {
	session := Session{
		safeError: func(err error) error { return err },
		redact:    func(text string) string { return text },
	}
	for _, tc := range []struct {
		name, envelope string
		wantErr        bool
	}{
		{"explicit null", `{"status":"ok","retcode":0,"data":null}`, false},
		{"omitted data", `{"status":"ok","retcode":0}`, true},
		{"omitted retcode", `{"status":"ok","data":null}`, true},
		{"async with zero", `{"status":"async","retcode":0,"data":null}`, true},
		{"async with nonzero", `{"status":"async","retcode":1,"data":null}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var received apiResult
			if err := json.Unmarshal([]byte(tc.envelope), &received.response); err != nil {
				t.Fatal(err)
			}
			var result SynchronousData
			err := session.decodeResult("test", received, &result)
			if (err != nil) != tc.wantErr || !tc.wantErr && string(result.Raw) != "null" {
				t.Fatalf("result = %s, error = %v; want error %t", result.Raw, err, tc.wantErr)
			}
			if received.response.Status == "async" {
				var raw json.RawMessage
				if err := session.decodeResult("test", received, &raw); err != nil || string(raw) != "null" {
					t.Fatalf("regular async result = %s, error = %v; want raw null with no error", raw, err)
				}
			}
		})
	}
}

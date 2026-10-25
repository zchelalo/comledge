package v1

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestWriteFileListKeepsEmptyDataArray(t *testing.T) {
	for name, items := range map[string][]fileResponse{
		"allocated empty slice": make([]fileResponse, 0),
		"nil slice":             nil,
	} {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()

			writeFileList(recorder, items, "", 10, "request-id")

			var body map[string]json.RawMessage
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			data, ok := body["data"]
			if !ok {
				t.Fatal("empty file list omitted the data field")
			}
			if string(data) != "[]" {
				t.Fatalf("data = %s, want []", data)
			}
		})
	}
}

package steal

import (
	"bytes"
	"mime"
	"mime/multipart"
	"testing"
)

func TestStickerForm(t *testing.T) {
	contentType, body, err := stickerForm("wave", "png", []byte("image"))
	if err != nil {
		t.Fatal(err)
	}
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		t.Fatal(err)
	}
	form, err := multipart.NewReader(bytes.NewReader(body), params["boundary"]).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	if form.Value["name"][0] != "wave" || form.Value["tags"][0] != "wave" || len(form.File["file"]) != 1 {
		t.Fatalf("bad form: %v", form.Value)
	}
}

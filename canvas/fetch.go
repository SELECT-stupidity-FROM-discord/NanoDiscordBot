package canvas

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 15 * time.Second}

// Avatar downloads a Discord avatar, taking the still frame of animated ones.
func Avatar(url string) (image.Image, error) {
	res, err := client.Get(strings.Replace(url, ".gif", ".png", 1))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("avatar download failed: %s", res.Status)
	}
	avatar, _, err := image.Decode(io.LimitReader(res.Body, 4<<20))
	return avatar, err
}

package steal

import (
	"bytes"
	"errors"
	"mime/multipart"
	"net/textproto"

	"github.com/bwmarrin/discordgo"
)

func stickerURL(st *discordgo.StickerItem) (url, ext string, err error) {
	switch st.FormatType {
	case discordgo.StickerFormatTypePNG, discordgo.StickerFormatTypeAPNG:
		return discordgo.EndpointCDN + "stickers/" + st.ID + ".png", "png", nil
	case discordgo.StickerFormatTypeGIF:
		return "https://media.discordapp.net/stickers/" + st.ID + ".gif", "gif", nil
	}
	return "", "", errors.New("built-in Lottie stickers can't be uploaded to a server")
}

func stickerForm(name, ext string, data []byte) (contentType string, body []byte, err error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, field := range [][2]string{{"name", name}, {"description", ""}, {"tags", name}} {
		if err := w.WriteField(field[0], field[1]); err != nil {
			return "", nil, err
		}
	}
	part, err := w.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="file"; filename="sticker.` + ext + `"`},
		"Content-Type":        {"image/" + ext},
	})
	if err != nil {
		return "", nil, err
	}
	if _, err := part.Write(data); err != nil {
		return "", nil, err
	}
	if err := w.Close(); err != nil {
		return "", nil, err
	}
	return w.FormDataContentType(), buf.Bytes(), nil
}

func addSticker(s *discordgo.Session, guildID string, st *discordgo.StickerItem) error {
	url, ext, err := stickerURL(st)
	if err != nil {
		return err
	}
	data, err := download(url)
	if err != nil {
		return err
	}
	contentType, body, err := stickerForm(st.Name, ext, data)
	if err != nil {
		return err
	}
	endpoint := discordgo.EndpointGuildStickers(guildID)
	_, err = s.RequestRaw("POST", endpoint, contentType, body, endpoint, 0, discordgo.WithRetryOnRatelimit(false))
	return err
}

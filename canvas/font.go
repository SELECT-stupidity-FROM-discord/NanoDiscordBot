package canvas

import (
	_ "embed"

	"golang.org/x/image/font/opentype"
)

var (
	//go:embed fonts/IBMPlexSans-SemiBold.ttf
	semiBoldFile []byte
	//go:embed fonts/IBMPlexSans-Regular.ttf
	regularFile []byte
	//go:embed fonts/IBMPlexMono-Medium.ttf
	monoFile []byte

	SemiBold, Regular, Mono = parse(semiBoldFile), parse(regularFile), parse(monoFile)
)

func parse(file []byte) *opentype.Font {
	f, err := opentype.Parse(file)
	if err != nil {
		panic(err)
	}
	return f
}

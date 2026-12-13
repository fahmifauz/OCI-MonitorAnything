package telegram

import (
	_ "embed"
)

//go:embed fonts/Inter-Regular.ttf
var fontInterRegular []byte

//go:embed fonts/Inter-SemiBold.ttf
var fontInterSemiBold []byte

//go:embed fonts/Inter-Bold.ttf
var fontInterBold []byte

//go:embed fonts/JetBrainsMono-Regular.ttf
var fontMonoRegular []byte

//go:embed fonts/JetBrainsMono-Bold.ttf
var fontMonoBold []byte

//go:embed fonts/logo-mark.png
var embeddedLogoMarkPNG []byte

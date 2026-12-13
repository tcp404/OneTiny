package resource

import "embed"

//go:embed template/* logo/* upload/* icons/*
var FS embed.FS

package resource

import "embed"

//go:embed template/* logo/* upload/*
var FS embed.FS

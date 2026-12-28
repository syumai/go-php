package php

import (
	"embed"
	"io/fs"
)

//go:embed LICENSE LICENSE.* NOTICE.* DISTRIBUTION.md php-wasi.sha256
var distributionFiles embed.FS

// DistributionFiles returns the interpreter's third-party notices and build identity.
// Applications must also account for their own code, modules and assets.
func DistributionFiles() fs.FS { return distributionFiles }

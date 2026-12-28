package php

import (
	"io/fs"

	"github.com/syumai/phpwasm2go"
)

// DistributionFiles returns the interpreter's license, component notices and
// build identity. Applications must also account for their own code and assets.
func DistributionFiles() fs.FS { return wasm2go.DistributionFiles() }

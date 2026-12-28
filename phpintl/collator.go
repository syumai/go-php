// Package phpintl retains the original collation helper for compatibility.
package phpintl

import (
	"context"
	"fmt"

	php "github.com/syumai/go-php"
)

// EnableCollation checks that PHP provides ICU collation.
//
// Deprecated: PHP now loads ext-intl by default. Use Collator directly.
func EnableCollation(rt *php.PHP) error {
	r, err := rt.Eval(context.Background(), `echo (int)extension_loaded('intl');`)
	if err != nil {
		return err
	}
	if r.Error != nil {
		return r.Error
	}
	if r.Stdout != "1" {
		return fmt.Errorf("PHP intl extension unavailable")
	}
	return nil
}

// Package phpintl provides opt-in PHP internationalization helpers for Go.
package phpintl

import (
	"context"
	"fmt"
	"strings"

	php "github.com/syumai/go-php"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// EnableCollation installs the comparison subset of PHP Collator for Eval and
// RunFile. It uses x/text locale tables, which may differ from ICU.
func EnableCollation(rt *php.PHP) error {
	if err := rt.Bind("gphp_collate_compare", compare); err != nil {
		return err
	}
	r, err := rt.Eval(context.Background(), `
if (!class_exists('Collator', false)) {
 class Collator {
    public function __construct(private string $locale) {}
    public static function create(string $locale): ?Collator { return new self($locale); }
    public function compare(string $string1, string $string2): int|false {
        return gphp_collate_compare($this->locale, $string1, $string2);
    }
 }
 function collator_create(string $locale): ?Collator { return Collator::create($locale); }
 function collator_compare(Collator $object, string $string1, string $string2): int|false {
    return $object->compare($string1, $string2);
 }
}
`)
	if err != nil {
		return err
	}
	if r.Error != nil {
		return r.Error
	}
	return nil
}

func compare(_ context.Context, args []php.Value) (php.Value, error) {
	if len(args) != 3 {
		return php.Value{}, fmt.Errorf("expected locale and two strings")
	}
	var values [3]string
	for i, arg := range args {
		v, err := php.As[string](arg)
		if err != nil {
			return php.Value{}, err
		}
		values[i] = v
	}
	locale, _, _ := strings.Cut(values[0], ".")
	tag := language.Und
	if locale != "" && locale != "C" && locale != "POSIX" {
		var err error
		tag, err = language.Parse(strings.ReplaceAll(locale, "_", "-"))
		if err != nil {
			return php.ValueOf(false), nil
		}
	}
	return php.ValueOf(collate.New(tag).CompareString(values[1], values[2])), nil
}

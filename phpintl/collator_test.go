package phpintl

import (
	php "github.com/syumai/go-php"
	"testing"
)

func TestCollation(t *testing.T) {
	ctx := t.Context()
	rt, err := php.New(php.Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	if err := EnableCollation(rt); err != nil {
		t.Fatal(err)
	}
	result, err := rt.Eval(ctx, `
echo json_encode([
 collator_create('de_DE')->compare('Österreich', 'Zeta') < 0,
 collator_compare(new Collator('sv_SE.UTF-8'), 'Ö', 'Z') > 0,
 Collator::create('')->compare('same', 'same'),
 extension_loaded('intl')
]);`)
	if err != nil || result.Stdout != "[true,true,0,false]" || result.Error != nil {
		t.Fatalf("%+v %v", result, err)
	}
}

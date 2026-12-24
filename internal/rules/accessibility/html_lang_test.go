package accessibility

import "testing"

func TestHTMLLang(t *testing.T) {
	runCases(t, htmlLang{}, []string{
		`<!doctype html><html lang="en"><title>x</title></html>`,
		`<html lang="en-GB"></html>`,
		`<html lang="zh-Hant-TW"></html>`,
		`<html lang="pt-br"></html>`,
	}, []diagCase{
		{`<!doctype html><title>x</title>`, 1},
		{`<html lang=""></html>`, 1},
		{`<html lang="english"></html>`, 1},
		{`<html lang="en US"></html>`, 1},
	})
}

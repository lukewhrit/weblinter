package accessibility

import "testing"

func TestImageAlt(t *testing.T) {
	runCases(t, imageAlt{}, []string{
		`<img src="a.png" alt="A chart">`,
		`<img src="a.png" alt="">`,
		`<img src="a.png" role="presentation"> <img src="b.png" role="none">`,
		`<img src="a.png" aria-label="Logo"> <img src="b.png" title="Logo">`,
		`<span id="cap">Sales by month</span><img src="a.png" aria-labelledby="cap">`,
		`<img src="a.png" aria-hidden="true"> <div hidden><img src="b.png"></div>`,
		`<input type="image" src="go.png" alt="Search">`,
		`<map><area href="/a" alt="Region A"><area alt="not a link"></map>`,
		`<template><img src="a.png"></template>`,
	}, []diagCase{
		{`<img src="a.png">`, 1},
		{`<img src="a.png" aria-labelledby="missing">`, 1},
		{`<img src="a.png" aria-label="  ">`, 1},
		{`<input type="image" src="go.png" alt="">`, 1},
		{`<map><area href="/a"><area href="/b" alt=""></map>`, 2},
		{`<picture><source srcset="a.webp"><img src="a.jpg"></picture><img src="b.png">`, 2},
	})
}

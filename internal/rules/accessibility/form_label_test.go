package accessibility

import "testing"

func TestFormLabel(t *testing.T) {
	runCases(t, formLabel{}, []string{
		`<label for="e">Email</label><input id="e" type="email">`,
		`<label>Email <input type="email"></label>`,
		`<input type="search" aria-label="Search">`,
		`<span id="q">Query</span><input aria-labelledby="q">`,
		`<input title="Search">`,
		`<input type="hidden" name="csrf"> <input type="submit"> <input type="reset"> <input type="button" value="x"> <input type="image" alt="Go" src="g.png">`,
		`<label for="s">Size</label><select id="s"><option>S</option></select>`,
		`<label>Message <textarea></textarea></label>`,
		`<input hidden> <div aria-hidden="true"><input></div>`,
	}, []diagCase{
		{`<input type="text">`, 1},
		{`<input placeholder="Email">`, 1},
		{`<label for="other">Email</label><input id="e">`, 1},
		{`<select><option>S</option></select><textarea></textarea>`, 2},
		{`<input type="checkbox"> <input type="radio">`, 2},
	})
}

package etree

import "testing"

func TestCharDataSetterCentralizesWhitespaceAndCData(t *testing.T) {
	text := NewText(" ")
	checkBoolEq(t, text.IsWhitespace(), true)
	checkBoolEq(t, text.IsCData(), false)
	checkIntEq(t, int(text.flags), 0)

	text.SetData("not whitespace")
	checkBoolEq(t, text.IsWhitespace(), false)
	text.SetData("\r\n\t ")
	checkBoolEq(t, text.IsWhitespace(), true)

	cdata := NewCData(" ")
	checkBoolEq(t, cdata.IsCData(), true)
	checkBoolEq(t, cdata.IsWhitespace(), true)
	cdata.SetData("plain content")
	checkBoolEq(t, cdata.IsCData(), true)
	checkBoolEq(t, cdata.IsWhitespace(), false)

	doc := NewDocument()
	root := doc.CreateElement("root")
	root.SetCData("old")
	first := root.Child[0].(*CharData)
	checkBoolEq(t, first.IsCData(), true)

	root.SetText("new")
	checkIntEq(t, len(root.Child), 1)
	first = root.Child[0].(*CharData)
	checkStrEq(t, first.Data, "new")
	checkBoolEq(t, first.IsCData(), false)
	checkIntEq(t, int(first.flags), 0)

	root.SetText(" \n ")
	first = root.Child[0].(*CharData)
	checkBoolEq(t, first.IsWhitespace(), true)
	checkBoolEq(t, first.IsCData(), false)
}

func TestTextAlignsWithCharDataRunAndPathPredicate(t *testing.T) {
	doc := newDocumentFromString(t, `<root><v>new<!-- comment -->old</v><other>x</other></root>`)
	v := doc.FindElement("//v")
	checkStrEq(t, v.Text(), "new")

	matchingPaths := []string{
		`//root[v='new']`,
		`//v[text()='new']`,
	}
	for _, path := range matchingPaths {
		elements := doc.FindElements(path)
		checkIntEq(t, len(elements), 1)
	}

	nonMatchingPaths := []string{
		`//root[v='newold']`,
		`//v[text()='newold']`,
	}
	for _, path := range nonMatchingPaths {
		elements := doc.FindElements(path)
		checkIntEq(t, len(elements), 0)
	}

	v.SetText("NEW")
	output, err := doc.WriteToString()
	if err != nil {
		t.Fatal("etree: failed to serialize document")
	}
	checkStrEq(t, output, `<root><v>NEW<!-- comment -->old</v><other>x</other></root>`)
	checkStrEq(t, v.Text(), "NEW")
}

func TestUnindentRecognizesInlineAndLayoutWhitespace(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "same-line space between inline elements",
			input: `<root><a>a</a> <b>b</b></root>`,
			want:  `<root><a>a</a> <b>b</b></root>`,
		},
		{
			name:  "same-line tab between inline elements",
			input: "<root><a>a</a>\t<b>b</b></root>",
			want:  "<root><a>a</a>\t<b>b</b></root>",
		},
		{
			name:  "line indentation is removed",
			input: "<root>\n  <a>a</a>\n  <b>b</b>\n</root>",
			want:  `<root><a>a</a><b>b</b></root>`,
		},
		{
			name:  "tabs and CRLF indentation are removed",
			input: "<root>\r\n\t<a>a</a>\r\n\t<b>b</b>\r\n</root>",
			want:  `<root><a>a</a><b>b</b></root>`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			doc := newDocumentFromString(t, test.input)
			doc.Unindent()
			output, err := doc.WriteToString()
			if err != nil {
				t.Fatal("etree: failed to serialize document")
			}
			checkStrEq(t, output, test.want)
		})
	}

	doc := NewDocument()
	root := doc.CreateElement("root")
	root.CreateElement("child")
	root.SetText("\n  ")
	doc.Unindent()
	output, err := doc.WriteToString()
	if err != nil {
		t.Fatal("etree: failed to serialize document")
	}
	checkStrEq(t, output, `<root><child/></root>`)

	doc = NewDocument()
	root = doc.CreateElement("root")
	root.CreateElement("child")
	root.SetText(" ")
	doc.Unindent()
	output, err = doc.WriteToString()
	if err != nil {
		t.Fatal("etree: failed to serialize document")
	}
	checkStrEq(t, output, `<root> <child/></root>`)
}

func TestUnindentPreserveLeafWhitespaceSetting(t *testing.T) {
	for _, preserve := range []bool{false, true} {
		doc := newDocumentFromString(t, `<root>  </root>`)
		settings := NewIndentSettings()
		settings.Spaces = NoIndent
		settings.PreserveLeafWhitespace = preserve
		doc.IndentWithSettings(settings)

		output, err := doc.WriteToString()
		if err != nil {
			t.Fatal("etree: failed to serialize document")
		}
		if preserve {
			checkStrEq(t, output, `<root>  </root>`)
		} else {
			checkStrEq(t, output, `<root/>`)
		}
	}
}

func TestReadWritePreservesWhitespaceAndComments(t *testing.T) {
	inputs := []string{
		`<root><a>a</a> <b>b</b></root>`,
		"<root>\n\t<a>a</a>\n\t<b>b</b>\n</root>",
		`<root>new<!-- comment -->old</root>`,
	}

	for _, input := range inputs {
		doc := newDocumentFromString(t, input)
		output, err := doc.WriteToString()
		if err != nil {
			t.Fatal("etree: failed to serialize document")
		}
		checkStrEq(t, output, input)
	}
}

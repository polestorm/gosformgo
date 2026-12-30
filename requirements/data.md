# Form data (DATA)

Data document `*.sdata.xml` according to ADR 0061: the form's values separate from the template.

Status: accepted

| ID | Requirement |
|---|---|
| DATA-001 | Every gallery example has a data file; data loaded into the preview comes back from the window (`Window.Data`) byte for byte. |
| DATA-002 | `ReadData` rejects a document without `<data>` in the namespace `urn:polestorm:sform:data`, with an unknown element or attribute, with a value without a name or given twice, with a mix of `<field>`, `<row>` and `<item>`, broken XML and XML nested too deep, and for file contents (`<content id>` at the end, reference `contentref` with `size`): a reference without content, content without a reference, `id` twice, a size that does not match the content and content that is not base64; every error has a fixed code and a line. |
| DATA-003 | Values go to the controls according to the form: text, a number with a dot, an ISO 8601 date, yes/no, a choice item, grid rows, a tree from nesting. A name the form does not have, a row field the record does not have, a value that does not fit the type and a value outside the items written in the form file (as in the data schema) give an error with a code and a line of the document; data of another form is rejected. |
| DATA-005 | `DataSchema` gives for a form the XSD 1.1 schema of its data: every value and every field of a record has the type of its name (`xs:alternative`), a choice from items in the file only their values; an unknown name, a repeated value and a reference to file contents that do not exist are errors. The schema accepts the data of every gallery example (checked by goxsdgo in the module `xsdcheck`). |
| DATA-006 | The command `sform`: `data` writes out the data the preview invents, `check FORM DATA` checks a data document against the form with a code and a line, `dataschema` writes out the data schema. |
| DATA-004 | The page `/play/` shows the form file and the data file of an example in two editor tabs; the preview takes values from the data, and an error in the data points to the data document and its line. |
| DATA-007 | A preview without a data document draws from the sample data `Preview.SampleData`: the window's data right after start is that data byte for byte, and the same form with that data given explicitly gives the same page. |

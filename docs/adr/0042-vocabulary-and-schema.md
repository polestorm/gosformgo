# 0042 Public description of the vocabulary and the XSD schema

Status: accepted [U] · 2026-12-18

## Context

ADR 0004 point 22 announced an XSD schema derived from the registry, to be done before v0.1.0. The SLOGIC session (the
compiler of the scripting language for forms) asked for the list of events, properties and actions of every element,
so as not to keep a second copy of the vocabulary. Both goals need the same thing: a description of the registry
exposed to the outside. Michał chose this work on 2026-12-18 („rób 1” – "do 1").

## Decision

1. **[U] One source: `sform.Vocabulary()`.** The existing description (attributes, children; the controls page uses
   it) gets: `Text` (an element with content), `Control`, `Clickable`, `RowScope`, `Root`, a list of events `Events`
   (the attribute, the event name without `on`, whether the procedure gets a row number) and `When` at an attribute
   that only a value of another one allows (editor options on a column: `decimals` with `type=number`). An attribute
   with `Program` (a value in braces) is a property that the program can change at run time.
2. **[U] `sform schema` writes XSD 1.0 from this description**, kept in `schema/sform.xsd`; a test in `sform` checks
   that the file is current (`-update` regenerates it). Every element has its own complex type, so the same attribute
   can mean different things in two elements (`type` on a column and on a button, ADR 0041). Only `<form>` is global:
   a file cannot start with another element. Children in any order and number (`xs:choice`); the value `{Name}` as a
   union with the attribute type.
3. **[U] The schema accepts everything the parser accepts, but checks less.** Outside XSD 1.0 remain: an attribute
   dependent on another (`When`), `type` together with `onclick`, uniqueness of names, one menu and one status bar,
   the order of `@top` and `@bottom`, element rules (`check`). The full check is `sform check`.
4. **[U] The root element may point to a schema**: the parser skips `xmlns:xsi` and `xsi:noNamespaceSchemaLocation` on
   `<form>` (a hint for an editor, not part of the form); on other elements it is still an error.
5. **[U] Checking with a validator in a separate module `tools/schemacheck`** with `goxsdgo` v0.7.1 (signed tag,
   family module, rule "I"): every `*.sform.xml` file of the repository that the parser accepts is valid according to
   the schema, and files with an unknown element, attribute, a value outside the list, without a required name or not
   starting with `<form>` are rejected. The library stays without dependencies (K8).
6. **[U] `sform vocabulary`** writes the description as JSON for tools outside Go.
7. **[P] Descriptions of elements, attributes and values in the vocabulary** (2026-12-22, Michał's request through
   STUDIO: a hint in the editor „jak w popularnych edytorach” – "as in popular editors"). The single source stays in
   Go, and the schema is generated from it automatically:
   - `ElementInfo.Doc`, `AttributeInfo.Doc` and `AttributeInfo.ValueDocs` (value → description, only where the
     meaning is not obvious); in English, one or two sentences, without markup;
   - the description of a shared attribute (`caption`, `hint`, `enabled`, `update` …) stands once, in `sform/docs.go`;
     an element refines it or describes its own attributes with the field `docs` at its `register` (key `attribute` or
     `attribute=value`), and itself with the field `doc`. So the description sits where the element is (the rule
     "every element in its own file"), not in a separate data file that could easily drift from the registry;
   - `Schema` and `Schema11` write the descriptions as `<xs:annotation><xs:documentation xml:lang="en">` at the element
     type, the attribute and a list value, so external XML editors show them too;
   - `Default` also gives the default value of an attribute with a list (`as="field"`, `editing="row"`,
     `layout="auto"`), when its behaviour does not depend on the container; an inherited attribute has it only on
     `<form>`;
   - the test `TestVocabularyDocs` checks the style, typos in keys and that every element and each of its attributes
     has a description, so a new element without a description will not pass. The descriptions were written on
     2026-12-22 in four batches in STUDIO's order (the most frequent controls; the elements of every window; menu,
     bars, split, wizard, tree, calendar; the rest).
8. **[U] The element's group in the editor palette: `ElementInfo.Category`** (Michał, 2026-12-25: „dodaj Category
   z poprawkami” – "add Category with the corrections", at the request of STUDIO, whose palette is divided into
   captioned groups and which kept the assignment in its own table). Values from the list `sform.Categories`, in a fixed
   order: `fields`, `layout`, `actions`, `views`, `records`, `window`. The order of groups on screen and of elements in
   a group stays on the editor side. **[P]** The element gives its group at registration (`category`), not a list in
   the core (`TestCoreNamesNoElement`); every element that stands on its own in a form has it (in the content, at the
   top, at the bottom, as a whole window), while parts of other elements (column, item, wizard page) and the form do
   not (`TestElementCategories`, requirement API-009). The assignment comes from STUDIO's division with two
   corrections: `status` (status bar) in `window`, and `button` and `buttons` in their own group `actions` instead of
   `layout`:
   - `fields`: edit number date check choice lookup file files signature;
   - `layout`: group row note split wizard;
   - `actions`: button buttons;
   - `views`: grid tree checklist calendar chart matrix tiles sortlist transfer viewer diff progress;
   - `records`: comments history links lifecycle stages causes measurements;
   - `window`: appbar toolbar menu debug status.
   The form file and the schema do not change: this is a description for tools.
9. **[P] An upper limit for numbers that the drawing repeats** (2026-12-29, after a `FuzzForm` finding on 312145b:
   `<edit lines="166660">` occupied the text view for 1.6 s and 2 GB of allocations, and the time grew linearly with
   the number). An integer attribute may have an upper limit in the registry (`intUpTo`). `checkRaw` checks it, so it
   applies to the file (`sform.bad-value` with a line) and to `Control.Set`. The vocabulary gives it in
   `AttributeInfo.Max`, and both schemas as `xs:maxInclusive`. Limits: `lines` in `<edit>` and `<debug>` at most 100
   (`maxLines`; a taller field is not visible anyway), `decimals` in `<number>`, in a grid column and in
   `<measurements>` at most 200 (`maxPlaces`, that is how many digits a number has; the average in a column summary
   used to divide to any number of places). Numbers that repeat nothing stay without a limit: `maxlength`, `pagesize`
   (the program supplies the rows), `duedays`; the date `step` and `steps` in `<causes>` had limits already.

## Consequences

- The slogic compiler can read `sform.Vocabulary()` (or the JSON) instead of its own list. Actions on data (adding and
  deleting a row) and the entry point for a target that is not a Go struct are separate work (ADR 0041, SLOGIC need
  no. 2).
- A new element gets into the schema by itself; a change of the registry requires
  `go test ./sform -run TestSchemaIsCurrent -update` and a review of the difference in `schema/sform.xsd`.

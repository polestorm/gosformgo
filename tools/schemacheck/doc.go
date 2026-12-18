// Package schemacheck checks the XML Schema of the format (schema/sform.xsd) against every form file of the
// repository with goxsdgo, an XSD 1.0 validator: a file the library accepts must be valid by the schema. It
// is a separate module so that the library keeps no dependencies.
package schemacheck

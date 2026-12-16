package v1

// JSON is a raw JSON value.
type JSON []byte

// JSONSchemaProps is the generated schema type whose DeepCopy is hand-written
// because deepcopy-gen cannot copy its interface-typed fields.
type JSONSchemaProps struct {
	Ref     *string
	Example *JSON
}

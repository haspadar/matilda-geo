package importer

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"maps"
	"slices"
)

// AmbiguousCode keeps per-source records at the top level of the report.
type AmbiguousCode struct {
	Code    string              `json:"code"`
	Status  string              `json:"status"`
	Records map[string][]Record `json:",embed"`
	order   []string
}

func ambiguousCode(g Group, sources []Source) AmbiguousCode {
	a := AmbiguousCode{Code: g.Code, Status: "ambiguous", Records: g.Records}
	for _, source := range sources {
		a.order = append(a.order, source.Name)
	}
	return a
}

// MarshalJSONTo preserves the profile's source order, including empty arrays.
func (a AmbiguousCode) MarshalJSONTo(enc *jsontext.Encoder) error {
	for _, token := range []jsontext.Token{
		jsontext.BeginObject,
		jsontext.String("code"), jsontext.String(a.Code),
		jsontext.String("status"), jsontext.String(a.Status),
	} {
		if err := enc.WriteToken(token); err != nil {
			return err
		}
	}
	order := a.order
	if order == nil {
		order = slices.Sorted(maps.Keys(a.Records))
	}
	for _, name := range order {
		if err := enc.WriteToken(jsontext.String(name)); err != nil {
			return err
		}
		if err := json.MarshalEncode(enc, a.Records[name]); err != nil {
			return err
		}
	}
	return enc.WriteToken(jsontext.EndObject)
}

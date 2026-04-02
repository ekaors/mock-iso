package spec

import (
	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/field"
	"github.com/moov-io/iso8583/padding"
	"github.com/moov-io/iso8583/prefix"
	"github.com/moov-io/iso8583/sort"
)

var TestSpec = &iso8583.MessageSpec{
	Name: "ISO 8583 v1987 ASCII",
	Fields: map[int]field.Field{
		0: field.NewString(&field.Spec{
			Length:      4,
			Description: "Message Type Indicator",
			Enc:         encoding.ASCII,
			Pref:        prefix.ASCII.Fixed,
		}),
		1: field.NewBitmap(&field.Spec{
			Length:      16,
			Description: "Bitmap",
			Enc:         encoding.BytesToASCIIHex,
			Pref:        prefix.Hex.Fixed,
		}),
		2: field.NewComposite(&field.Spec{
			Length:      16,
			Description: "example with a tag with encoding",
			Pref:        prefix.EBCDIC.LLL,
			Tag: &field.TagSpec{
				Length: 2,
				Enc:    encoding.EBCDIC,
				Pad:    padding.Left('0'),
				Sort:   sort.StringsByInt,
			},
			Subfields: map[string]field.Field{
				"1": field.NewComposite(&field.Spec{
					Length:      7,
					Description: "example subfield with nested subfields",
					Pref:        prefix.EBCDIC.Fixed,
					Tag: &field.TagSpec{
						Sort: sort.StringsByInt,
					},
					Subfields: map[string]field.Field{
						"1": field.NewString(&field.Spec{
							Length:      4,
							Description: "Date",
							Enc:         encoding.EBCDIC,
							Pref:        prefix.EBCDIC.Fixed,
						}),
						"2": field.NewString(&field.Spec{
							Length:      3,
							Description: "Data",
							Enc:         encoding.EBCDIC,
							Pref:        prefix.EBCDIC.Fixed,
						}),
					},
				}),
				"2": field.NewNumeric(&field.Spec{
					Length:      5,
					Description: "num field",
					Enc:         encoding.EBCDIC,
					Pref:        prefix.EBCDIC.Fixed,
					Pad:         padding.Left('0'),
				}),
			},
		}),
		30: field.NewNumeric(&field.Spec{
			Length:      5,
			Description: "field key that is not next number",
			Enc:         encoding.EBCDIC,
			Pref:        prefix.EBCDIC.Fixed,
			Pad:         padding.Left('0'),
		}),
	},
}

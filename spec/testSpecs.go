package spec

import (
	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583/encoding"
	"github.com/moov-io/iso8583/field"
	"github.com/moov-io/iso8583/padding"
	"github.com/moov-io/iso8583/prefix"
	"github.com/moov-io/iso8583/sort"
	"github.com/moov-io/iso8583/specs"
	"log"
	"os"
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
							Pref:        prefix.BerTLV,
						}),
						"2": field.NewHex(&field.Spec{
							Length:      3,
							Description: "Data",
							Enc:         encoding.Binary,
							Pref:        prefix.Binary.Fixed,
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

func GetSpecByPath(path string) (*iso8583.MessageSpec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("failed to read spec file: %v", err)
		return nil, err
	}

	return specs.Builder.ImportJSON(data)
}

//var POSSpec = &iso8583.MessageSpec{
//	Name: "ISO 8583 GPB POS",
//	Fields: map[int]field.Field{
//		0: field.NewString(&field.Spec{
//			Length:      4,
//			Description: "Message Type Indicator",
//			Enc:         encoding.ASCII,
//			Pref:        prefix.ASCII.Fixed,
//			//Pad: padding.NewLeftPadder('0'),
//		}),
//		1: field.NewBitmap(&field.Spec{
//			Length:      8,
//			Description: "Bitmap",
//			Enc:         encoding.Binary,
//			Pref:        prefix.Hex.Fixed,
//		}),
//		// Field 2: Primary account number (PAN) – variable, up to 19 digits
//		2: field.NewString(
//			&field.Spec{
//				Length:      19,
//				Description: "Primary Account Number",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.LL,
//			},
//		),
//
//		// Field 3: Processing code – 6 digits
//		3: field.NewString(
//			&field.Spec{
//				Length:      6,
//				Description: "Processing Code",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 4: Transaction amount – 12 digits
//		4: field.NewString(
//			&field.Spec{
//				Length:      12,
//				Description: "Transaction Amount",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//		// TODO: Field 7: Transmission date & time – 10 digits (MMDDhhmmss)
//		5: field.NewString(
//			&field.Spec{
//				Length:      13,
//				Description: "Transmission Date & Time",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 7: Transmission date & time – 10 digits (MMDDhhmmss)
//		7: field.NewString(
//			&field.Spec{
//				Length:      10,
//				Description: "Transmission Date & Time",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 11: Systems trace audit number – 6 digits
//		11: field.NewString(
//			&field.Spec{
//				Length:      6,
//				Description: "STAN",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 12: Local transaction time – 6 digits (HHMMSS)
//		12: field.NewString(
//			&field.Spec{
//				Length:      12,
//				Description: "Local Transaction Time",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 14: Local transaction date – 4 digits (MMDD)
//		14: field.NewString(
//			&field.Spec{
//				Length:      4,
//				Description: "Local Transaction Date",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//		// TODO: Field 14: Local transaction date – 4 digits (MMDD)
//		15: field.NewString(
//			&field.Spec{
//				Length:      6,
//				Description: "Local Transaction Date",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 22: Point of service entry mode – 3 digits
//		22: field.NewString(
//			&field.Spec{
//				Length:      3,
//				Description: "POS Entry Mode",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// TODO: Field 22: Point of service entry mode – 3 digits
//		24: field.NewString(
//			&field.Spec{
//				Length:      3,
//				Description: "POS Entry Mode",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 25: Point of service condition code – 2 digits
//		25: field.NewString(
//			&field.Spec{
//				Length:      2,
//				Description: "POS Condition Code",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// TODO: Field 22: Point of service entry mode – 3 digits
//		30: field.NewString(
//			&field.Spec{
//				Length:      13,
//				Description: "POS Entry Mode",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// TODO: 22: Point of service entry mode – 3 digits
//		34: field.NewString(
//			&field.Spec{
//				Length:      19,
//				Description: "POS Entry Mode",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.LL,
//			},
//		),
//
//		// Field 35: Track 2 data – variable, up to 37 digits
//		35: field.NewString(
//			&field.Spec{
//				Length:      37,
//				Description: "Track 2 Data",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.LL,
//			},
//		),
//
//		// Field 41: Card acceptor terminal ID – 8 alphanumeric
//		41: field.NewString(
//			&field.Spec{
//				Length:      8,
//				Description: "Terminal ID",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 42: Card acceptor ID code – 15 digits
//		42: field.NewString(
//			&field.Spec{
//				Length:      15,
//				Description: "Merchant ID",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// TODO: Field 42: Card acceptor ID code – 15 digits
//		44: field.NewString(
//			&field.Spec{
//				Length:      99,
//				Description: "Merchant ID",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.LL,
//			},
//		),
//
//		// TODO: Field 42: Card acceptor ID code – 15 digits
//		46: field.NewString(
//			&field.Spec{
//				Length:      999,
//				Description: "Merchant ID",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.LLL,
//			},
//		),
//
//		// TODO: Field 42: Card acceptor ID code – 15 digits
//		48: field.NewComposite(
//			&field.Spec{
//				Length:      999,
//				Description: "example with a tag with encoding",
//				Pref:        prefix.ASCII.LLL,
//				Tag: &field.TagSpec{
//					Length:         3,
//					Enc:            encoding.ASCII,
//					Pad:            padding.Left('0'),
//					Sort:           sort.StringsByInt,
//					PrefUnknownTLV: prefix.ASCII.Fixed,
//				},
//				Subfields: map[string]field.Field{
//					"001": field.NewString(&field.Spec{
//						Length:      255,
//						Description: "example subfield with nested subfields",
//						Pref:        prefix.ASCII.LLL,
//						Enc:         encoding.ASCII,
//					}),
//					"002": field.NewBinary(&field.Spec{
//						Length:      16,
//						Description: "num field",
//						Enc:         encoding.Binary,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//					"003": field.NewString(&field.Spec{
//						Length:      8,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.LLL,
//					}),
//					"004": field.NewString(&field.Spec{
//						Length:      99,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.LLL,
//					}),
//					"005": field.NewString(&field.Spec{
//						Length:      32,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.LLL,
//					}),
//					"006": field.NewString(&field.Spec{
//						Length:      99,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.LLL,
//					}),
//					"007": field.NewString(&field.Spec{
//						Length:      25,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.LLL,
//					}),
//					"008": field.NewString(&field.Spec{
//						Length:      25,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.LLL,
//					}),
//					"009": field.NewString(&field.Spec{
//						Length:      14,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.LLL,
//					}),
//					"010": field.NewString(&field.Spec{
//						Length:      99,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.LLL,
//					}),
//					"011": field.NewString(&field.Spec{
//						Length:      19,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.LLL,
//					}),
//					"013": field.NewComposite(&field.Spec{
//						Length:      6,
//						Description: "example with a tag with encoding",
//						Pref:        prefix.ASCII.Fixed,
//						Tag: &field.TagSpec{
//							Length:         1, // 0? TODO: ???
//							Enc:            encoding.ASCII,
//							Sort:           sort.StringsByInt,
//							PrefUnknownTLV: prefix.ASCII.Fixed,
//						},
//						Subfields: map[string]field.Field{
//							"1": field.NewString(&field.Spec{
//								Length:      1,
//								Description: "num field",
//								Enc:         encoding.ASCII,
//								Pref:        prefix.ASCII.Fixed,
//							}),
//							"2": field.NewString(&field.Spec{
//								Length:      1,
//								Description: "num field",
//								Enc:         encoding.ASCII,
//								Pref:        prefix.ASCII.Fixed,
//							}),
//							"3": field.NewString(&field.Spec{
//								Length:      4,
//								Description: "num field",
//								Enc:         encoding.ASCII,
//								Pref:        prefix.ASCII.Fixed,
//							}),
//						},
//					}),
//					"014": field.NewString(&field.Spec{
//						Length:      1,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//					"015": field.NewString(&field.Spec{
//						Length:      1,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//					"016": field.NewString(&field.Spec{
//						Length:      1,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//					"017": field.NewString(&field.Spec{
//						Length:      1,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "020": field.NewString(&field.Spec{
//						Length:      4,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "021": field.NewString(&field.Spec{
//						Length:      2,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "022": field.NewString(&field.Spec{
//						Length:      60,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "023": field.NewString(&field.Spec{
//						Length:      144,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "024": field.NewString(&field.Spec{
//						Length:      60,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "025": field.NewString(&field.Spec{
//						Length:      144,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "026": field.NewString(&field.Spec{
//						Length:      144,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "027": field.NewString(&field.Spec{
//						Length:      144,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "029": field.NewString(&field.Spec{
//						Length:      2,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "030": field.NewString(&field.Spec{
//						Length:      12,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "031": field.NewString(&field.Spec{
//						Length:      2,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "032": field.NewString(&field.Spec{
//						Length:      1,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "033": field.NewString(&field.Spec{
//						Length:      1,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "041": field.NewString(&field.Spec{
//						Length:      5,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "042": field.NewString(&field.Spec{
//						Length:      3,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//					"043": field.NewString(&field.Spec{
//						Length:      20,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//					"045": field.NewString(&field.Spec{
//						Length:      75,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//					"047": field.NewString(&field.Spec{
//						Length:      40,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//					"052": field.NewString(&field.Spec{
//						Length:      24,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//					"053": field.NewString(&field.Spec{
//						Length:      4,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "054": field.NewString(&field.Spec{
//						Length:      99,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "055": field.NewString(&field.Spec{
//						Length:      99,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "056": field.NewString(&field.Spec{
//						Length:      99,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "057": field.NewString(&field.Spec{
//						Length:      3,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "058": field.NewString(&field.Spec{
//						Length:      12,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "059": field.NewString(&field.Spec{
//						Length:      32,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "060": field.NewString(&field.Spec{
//						Length:      14,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "061": field.NewString(&field.Spec{
//						Length:      99,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "062": field.NewString(&field.Spec{
//						Length:      1,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "074": field.NewString(&field.Spec{
//						Length:      99,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "075": field.NewString(&field.Spec{
//						Length:      6,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}), "092": field.NewString(&field.Spec{
//						Length:      3,
//						Description: "num field",
//						Enc:         encoding.ASCII,
//						Pref:        prefix.ASCII.Fixed,
//					}),
//				}},
//		),
//
//		// Field 49: Currency code – 3 digits
//		49: field.NewString(
//			&field.Spec{
//				Length:      3,
//				Description: "Transaction Currency Code",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//		// TODO Field 49: Currency code – 3 digits
//		52: field.NewString(
//			&field.Spec{
//				Length:      16,
//				Description: "Transaction Currency Code",
//				Enc:         encoding.Binary,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//		// TODO Field 49: Currency code – 3 digits
//		53: field.NewString(
//			&field.Spec{
//				Length:      16,
//				Description: "Transaction Currency Code",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.LL,
//			},
//		),
//		// TODO Field 49: Currency code – 3 digits
//		54: field.NewComposite(
//			&field.Spec{
//				Length:      120,
//				Description: "Transaction Currency Code",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.LLL,
//				Subfields: map[string]field.Field{
//					"1": field.NewComposite(
//						&field.Spec{
//							Length:      20,
//							Description: "Transaction Currency Code",
//							Enc:         encoding.ASCII,
//							Pref:        prefix.ASCII.Fixed,
//							Subfields: map[string]field.Field{
//								"1": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"2": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}), "3": field.NewString(
//									&field.Spec{
//										Length:      3,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"4": field.NewString(
//									&field.Spec{
//										Length:      1,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"5": field.NewString(
//									&field.Spec{
//										Length:      12,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//							},
//						}),
//					"2": field.NewComposite(
//						&field.Spec{
//							Length:      20,
//							Description: "Transaction Currency Code",
//							Enc:         encoding.ASCII,
//							Pref:        prefix.ASCII.Fixed,
//							Subfields: map[string]field.Field{
//								"1": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Extended Settlement Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.LL,
//									},
//								),
//								"2": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Extended Settlement Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.LL,
//									},
//								),
//								"3": field.NewString(
//									&field.Spec{
//										Length:      3,
//										Description: "Extended Settlement Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.LL,
//									},
//								),
//								"4": field.NewString(
//									&field.Spec{
//										Length:      1,
//										Description: "Extended Settlement Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.LL,
//									},
//								),
//								"5": field.NewString(
//									&field.Spec{
//										Length:      12,
//										Description: "Extended Settlement Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.LL,
//									},
//								),
//							}}),
//					"3": field.NewComposite(
//						&field.Spec{
//							Length:      20,
//							Description: "Transaction Currency Code",
//							Enc:         encoding.ASCII,
//							Pref:        prefix.ASCII.Fixed,
//							Subfields: map[string]field.Field{
//								"1": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"2": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}), "3": field.NewString(
//									&field.Spec{
//										Length:      3,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"4": field.NewString(
//									&field.Spec{
//										Length:      1,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"5": field.NewString(
//									&field.Spec{
//										Length:      12,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//							},
//						}),
//					"4": field.NewComposite(
//						&field.Spec{
//							Length:      20,
//							Description: "Transaction Currency Code",
//							Enc:         encoding.ASCII,
//							Pref:        prefix.ASCII.Fixed,
//							Subfields: map[string]field.Field{
//								"1": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"2": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}), "3": field.NewString(
//									&field.Spec{
//										Length:      3,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"4": field.NewString(
//									&field.Spec{
//										Length:      1,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"5": field.NewString(
//									&field.Spec{
//										Length:      12,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//							},
//						}),
//					"5": field.NewComposite(
//						&field.Spec{
//							Length:      20,
//							Description: "Transaction Currency Code",
//							Enc:         encoding.ASCII,
//							Pref:        prefix.ASCII.Fixed,
//							Subfields: map[string]field.Field{
//								"1": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"2": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}), "3": field.NewString(
//									&field.Spec{
//										Length:      3,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"4": field.NewString(
//									&field.Spec{
//										Length:      1,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"5": field.NewString(
//									&field.Spec{
//										Length:      12,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//							},
//						}),
//					"6": field.NewComposite(
//						&field.Spec{
//							Length:      20,
//							Description: "Transaction Currency Code",
//							Enc:         encoding.ASCII,
//							Pref:        prefix.ASCII.Fixed,
//							Subfields: map[string]field.Field{
//								"1": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"2": field.NewString(
//									&field.Spec{
//										Length:      2,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}), "3": field.NewString(
//									&field.Spec{
//										Length:      3,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"4": field.NewString(
//									&field.Spec{
//										Length:      1,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//								"5": field.NewString(
//									&field.Spec{
//										Length:      12,
//										Description: "Transaction Currency Code",
//										Enc:         encoding.ASCII,
//										Pref:        prefix.ASCII.Fixed,
//									}),
//							},
//						}),
//				},
//			},
//		),
//		// TODO Field 49: Currency code – 3 digits
//		55: field.NewBinary(
//			&field.Spec{
//				Length:      510,
//				Description: "Extended Settlement Code",
//				Enc:         encoding.Binary,
//				Pref:        prefix.Binary.LLL,   ,.
//			},
//		),
//
//		// ----- Fields beyond 64 (require secondary bitmap) -----
//		// Field 65: Extended settlement code – variable
//		65: field.NewString(
//			&field.Spec{
//				Length:      10,
//				Description: "Extended Settlement Code",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.LL,
//			},
//		),
//
//		// Field 66: Settlement code – 2 digits
//		66: field.NewString(
//			&field.Spec{
//				Length:      2,
//				Description: "Settlement Code",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 70: Network management information code – 3 digits
//		70: field.NewString(
//			&field.Spec{
//				Length:      3,
//				Description: "Network Management Code",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//
//		// Field 100: Receiving institution ID – 11 digits
//		100: field.NewString(
//			&field.Spec{
//				Length:      11,
//				Description: "Receiving Institution ID",
//				Enc:         encoding.ASCII,
//				Pref:        prefix.ASCII.Fixed,
//			},
//		),
//	},
//}

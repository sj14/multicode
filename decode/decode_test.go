package decode

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
)

func TestWithoutAll(t *testing.T) {
	decoder := New(WithoutAll())
	for _, input := range []string{"01001000 01101001", "72 105", "4869", "SGk=", "\x0a\x02Hi"} {
		if _, enc := decoder.Decode([]byte(input)); enc != None {
			t.Errorf("Decode(%q) applied %v with all decoders disabled", input, enc)
		}
	}
}

func TestInvalidHexEscapes(t *testing.T) {
	decoder := New(WithoutAll(), WithHex())
	for _, input := range []string{`\x`, `\x4\x8`, `\xGG`, `\x4869`, `\x48\x`} {
		if _, enc := decoder.Decode([]byte(input)); enc != None {
			t.Errorf("Decode(%q) accepted invalid hex escapes", input)
		}
	}
}

func TestDecode(t *testing.T) {
	protoFields := []string{`type_url:"asd"`, `2:42`, `4:4`, `5:"\n\x14https://exa mple.com\x12\x08exa mple"`, `7:""`}

	type expect struct {
		encryption Encoding
		output     []byte
		alternate  []byte
	}

	testCases := []struct {
		description string
		given       []byte
		decodings   int
		expect      expect
	}{
		{
			description: "no encoding",
			given:       []byte("no encoding"),
			expect: expect{
				encryption: None,
				output:     []byte("no encoding"),
			},
		},
		{
			description: "bit",
			given:       []byte("01010100 01101000 01100101 00100000 01110001 01110101 01101001 01100011 01101011 00100000 01100010 01110010 01101111 01110111 01101110 00100000 11110000 10011111 10100110 10001010 00100000 01101010 01110101 01101101 01110000 01110011 00100000 01101111 01110110 01100101 01110010 00100000 00110001 00110011 00100000 01101100 01100001 01111010 01111001 00100000 11110000 10011111 10010000 10110110 00101110"),
			expect: expect{
				encryption: Bit,
				output:     []byte("The quick brown 🦊 jumps over 13 lazy 🐶."),
			},
		},
		{
			description: "bytes",
			given:       []byte("84 104 101 32 113 117 105 99 107 32 98 114 111 119 110 32 240 159 166 138 32 106 117 109 112 115 32 111 118 101 114 32 49 51 32 108 97 122 121 32 240 159 144 182 46"),
			expect: expect{
				encryption: Byte,
				output:     []byte("The quick brown 🦊 jumps over 13 lazy 🐶."),
			},
		},
		{
			description: "base64",
			given:       []byte(base64.StdEncoding.EncodeToString([]byte("This is a base64 test"))),
			expect: expect{
				encryption: Base64,
				output:     []byte("This is a base64 test"),
			},
		},
		{
			description: "hex",
			given:       []byte(hex.EncodeToString([]byte("This is a hex test"))),
			expect: expect{
				encryption: Hex,
				output:     []byte("This is a hex test"),
			},
		},
		{
			description: "0x hex",
			given:       []byte("0x" + hex.EncodeToString([]byte("This is a 0xHEX test"))),
			expect: expect{
				encryption: Hex,
				output:     []byte("This is a 0xHEX test"),
			},
		},
		{
			description: "escaped hex bytes",
			given:       []byte(`\x00\x48 \x69\xFf`),
			expect: expect{
				encryption: Hex,
				output:     []byte{0, 'H', 'i', 255},
			},
		},
		{
			description: "hex/base64",
			given:       []byte("Njg2NTZDNkM2RjIwNzQ2ODY1NzI2NQ=="),
			decodings:   2,
			expect: expect{
				encryption: Hex,
				output:     []byte("hello there"),
			},
		},
		{
			description: "proto/hex",
			given:       []byte("0a03617364102a20042a200a1468747470733a2f2f657861206d706c652e636f6d1208657861206d706c653a00"),
			decodings:   2,
			expect: expect{
				encryption: Proto,
				// Protobuf uses one or two spaces between fields depending on the build.
				output:    []byte(strings.Join(protoFields, " ")),
				alternate: []byte(strings.Join(protoFields, "  ")),
			},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.description, func(t *testing.T) {
			// initial decoding
			decoder := New()
			decoded, enc := decoder.Decode(tt.given)

			// apply as many decodings as specified
			for i := 1; i < tt.decodings; i++ {
				decoded, enc = decoder.Decode(decoded)
			}

			// assert results
			if enc != tt.expect.encryption {
				t.Fatalf("expected decoding %v, got %v", tt.expect.encryption, enc)
			}
			if tt.expect.alternate != nil && bytes.Equal(decoded, tt.expect.alternate) {
				return
			}
			if !bytes.Equal(decoded, tt.expect.output) {
				t.Fatalf("expected '%v', got '%v'", string(tt.expect.output), string(decoded))
			}
		})
	}
}

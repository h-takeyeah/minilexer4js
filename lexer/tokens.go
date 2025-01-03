package lexer

import "fmt"

type Kind int

type Token struct {
	Kind  Kind
	Start int
	End   int
	Value string
}

const (
	UNDETERMINED = iota
	EOF
	SKIP
	// 12.7 Names and Keywords
	IDENTIFIER
	// 12.8 Punctuators
	COLON
	COMMA
	L_BRACK
	L_CURLY
	L_PAREN
	R_BRACK
	R_CURLY
	R_PAREN
	SEMI_COLON
	// 12.9.1 Null Literals
	NULL
	// 12.9.2 Boolean Literals
	TRUE
	FALSE
	// 12.9.3 Numeric Literals
	DECIMAL
	// 12.9.4 String Literals
	STRING
)

func NewToken(kind Kind, value string) Token {
	return Token{
		Kind:  kind,
		Value: value,
	}
}

func (t Token) String() string {
	if t.isOneOfMany(IDENTIFIER, DECIMAL, STRING) {
		return fmt.Sprintf("%s (%s)", tokenKindString(t.Kind), t.Value)
	} else if t.Kind == UNDETERMINED {
		return fmt.Sprintf("falied to consume %q", t.Value)
	} else {
		return fmt.Sprintf("%s ()", tokenKindString(t.Kind))
	}
}

func (t Token) isOneOfMany(expected ...Kind) bool {
	for _, k := range expected {
		if t.Kind == k {
			return true
		}
	}
	return false
}

func tokenKindString(kind Kind) string {
	switch kind {
	case EOF:
		return "eof"
	case SKIP:
		return "skip"
	case IDENTIFIER:
		return "identifier"
	case COLON:
		return "colon"
	case COMMA:
		return "comma"
	case L_BRACK:
		return "l_brack"
	case L_CURLY:
		return "l_curly"
	case L_PAREN:
		return "l_paren"
	case R_BRACK:
		return "r_brack"
	case R_CURLY:
		return "r_curly"
	case R_PAREN:
		return "r_paren"
	case SEMI_COLON:
		return "semi_colon"
	case NULL:
		return "null"
	case TRUE:
		return "true"
	case FALSE:
		return "false"
	case DECIMAL:
		return "decimal"
	case STRING:
		return "string"
	default:
		return fmt.Sprintf("unknown (%d)", kind)
	}
}

package dynamicquery

import (
	"reflect"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

// bnf
// expression  := OrExpr
// orExpr      := AndExpr ("OR" AndExpr)*
// andExpr     := Condition ("AND" Condition)*
// condition   := column operator value

type FilterExpression struct {
	OrClauses []AndClause `parser:"@@ ('OR' @@)*"`
}

type AndClause struct {
	Conditions []Condition `parser:"@@ ('AND' @@)*"`
}

type Condition struct {
	ColumnPath []string `parser:"@Ident ('.' @Ident)*"` // path to column eg. roles.name -> ['roles', 'name']
	Operator   string   `parser:"@Operator"`
	Value      Value    `parser:"@@"`
}

type Value interface {
	// (kind, underying value)
	value() (reflect.Kind, any)
}

type Float struct {
	Value float64 `parser:"@Float"`
}
type Int struct {
	Value int `parser:"@Int"`
}
type String struct {
	Value string `parser:"@String"`
}
type Bool struct {
	Value bool `parser:"@('true' | 'false')"`
}

func (f Float) value() (reflect.Kind, any) {
	return reflect.Float64, f.Value
}

func (i Int) value() (reflect.Kind, any) {
	return reflect.Int, i.Value
}

func (s String) value() (reflect.Kind, any) {
	str := s.Value
	// de-quoting
	if len(str) >= 2 && str[0] == '\'' && str[len(str)-1] == '\'' {
		str = str[1 : len(str)-1]
	}
	return reflect.String, str
}

func (b Bool) value() (reflect.Kind, any) {
	return reflect.Bool, b.Value
}

// bnf
// expression  := order ("," order)*
// order      := ("+"|"-") column

type OrderExpression struct {
	Orders []OrderClause `parser:"@@ (',' @@)*"`
}

type OrderDirection string

const (
	ASC  OrderDirection = "-"
	DESC OrderDirection = "+"
)

func (d OrderDirection) ToSQL() string {
	if d == DESC {
		return "DESC"
	}
	return "ASC"
}

type OrderClause struct {
	Direction OrderDirection `parser:"@Dir"`
	Column    string         `parser:"@Ident"`
}

type Parser struct {
	exprParser  *participle.Parser[FilterExpression]
	orderParser *participle.Parser[OrderExpression]
}

var filterLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "Ident", Pattern: `[a-zA-Z_][a-zA-Z0-9_]*`},
	{Name: "String", Pattern: `'([^'\\]|\\.)*'`},
	{Name: "Float", Pattern: `\d+\.\d+`},
	{Name: "Int", Pattern: `\d+`},
	{Name: "Operator", Pattern: `(>=|<=|!=|>|<|=|~)`},
	{Name: "Dot", Pattern: `\.`},
	{Name: "whitespace", Pattern: `\s+`},
})

var orderLexer = lexer.MustSimple([]lexer.SimpleRule{
	{Name: "Dir", Pattern: `\+|-`},
	{Name: "Ident", Pattern: `[a-zA-Z_][a-zA-Z0-9_]*`},
	{Name: "Comma", Pattern: `,`},
	{Name: "whitespace", Pattern: `\s+`},
})

func NewParser() *Parser {
	exprParser := participle.MustBuild[FilterExpression](
		participle.Union[Value](Float{}, Int{}, String{}, Bool{}),
		participle.Lexer(filterLexer),
		participle.Elide("whitespace"),
	)

	orderParser := participle.MustBuild[OrderExpression](
		participle.Lexer(orderLexer),
		participle.Elide("whitespace"),
	)

	return &Parser{
		exprParser:  exprParser,
		orderParser: orderParser,
	}
}

func (p *Parser) ParseFilter(expression string) (*FilterExpression, error) {
	return p.exprParser.ParseString("", expression)
}

func (p *Parser) ParseOrder(expression string) (*OrderExpression, error) {
	return p.orderParser.ParseString("", expression)
}

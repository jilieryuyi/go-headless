package parser

import (
	"errors"
	"math/big"
	"regexp"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-headless/js/ast"
	"github.com/jilieryuyi/go-headless/js/file"
	"github.com/jilieryuyi/go-headless/js/token"
	"github.com/jilieryuyi/go-headless/js/unistring"
)

func firstErr(err error) error {
	switch err := err.(type) {
	case ErrorList:
		return err[0]
	}
	return err
}

var matchBeforeAfterSeparator = regexp.MustCompile(`(?m)^[ \t]*---$`)

func testParse(src string) (parser *_parser, program *ast.Program, err error) {
	defer func() {
		if tmp := recover(); tmp != nil {
			switch tmp := tmp.(type) {
			case string:
				if strings.HasPrefix(tmp, "SyntaxError:") {
					parser = nil
					program = nil
					err = errors.New(tmp)
					return
				}
			}
			panic(tmp)
		}
	}()
	parser = newParser("", src)
	program, err = parser.parse()
	return
}

func TestParseFile(t *testing.T) {
	tt(t, func() {
		_, err := ParseFile(nil, "", `/abc/`, 0)
		is(err, nil)

		_, err = ParseFile(nil, "", `/(?!def)abc/`, IgnoreRegExpErrors)
		is(err, nil)

		_, err = ParseFile(nil, "", `/(?!def)abc/; return`, IgnoreRegExpErrors)
		is(err, "(anonymous): Line 1:15 Illegal return statement")
	})
}

func TestParseFunction(t *testing.T) {
	tt(t, func() {
		test := func(prm, bdy string, expect interface{}) *ast.FunctionLiteral {
			function, err := ParseFunction(prm, bdy)
			is(firstErr(err), expect)
			return function
		}

		test("a, b,c,d", "", nil)

		test("a, b;,c,d", "", "(anonymous): Line 1:15 Unexpected token ;")

		test("this", "", "(anonymous): Line 1:11 Unexpected token this")

		test("a, b, c, null", "", "(anonymous): Line 1:20 Unexpected token null")

		test("a, b,c,d", "return;", nil)

		test("a, b,c,d", "break;", "(anonymous): Line 2:1 Illegal break statement")

		test("a, b,c,d", "{}", nil)
	})
}

func TestParserErr(t *testing.T) {
	tt(t, func() {
		test := func(input string, expect interface{}) (*ast.Program, *_parser) {
			parser := newParser("", input)
			program, err := parser.parse()
			is(firstErr(err), expect)
			return program, parser
		}

		test("", nil)

		program, parser := test(`
        var abc;
        break; do {
        } while(true);
    `, "(anonymous): Line 3:9 Illegal break statement")
		{
			stmt := program.Body[1].(*ast.BadStatement)
			is(parser.position(stmt.From).Column, 9)
			is(parser.position(stmt.To).Column, 16)
			is(parser.slice(stmt.From, stmt.To), "break; ")
		}

		s := string([]byte{0x22, 0x25, 0x21, 0x63, 0x28, 0x73, 0x74, 0x72, 0x69, 0x6e, 0x67, 0x3d, 0x25, 0x63, 0x25, 0x9c, 0x29, 0x25, 0x21, 0x5c, 0x28, 0x73, 0x74, 0x72, 0x69, 0x6e, 0x67, 0x3d, 0x5c, 0xe2, 0x80, 0xa9, 0x29, 0x78, 0x39, 0x63, 0x22})
		test(s, `(anonymous): Line 1:16 Invalid UTF-8 character`)

		test("{", "(anonymous): Line 1:2 Unexpected end of input")

		test("}", "(anonymous): Line 1:1 Unexpected token }")

		test("3ea", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("3in", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("3in []", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("3e", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("3e+", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("3e-", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("3x", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("3x0", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("0x", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("09", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("018", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("01.0", "(anonymous): Line 1:3 Unexpected number")

		test(".0.9", "(anonymous): Line 1:3 Unexpected number")

		test("0o3e1", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("01a", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("0x3in[]", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("\"Hello\nWorld\"", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("\u203f = 10", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("x\\", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("x\\\\", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("x\\u005c", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("x\\u002a", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("x\\\\u002a", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("/\n", "(anonymous): Line 1:1 Invalid regular expression: missing /")

		test("0 = 1", "(anonymous): Line 1:1 Invalid left-hand side in assignment")

		test("func() = 1", "(anonymous): Line 1:1 Invalid left-hand side in assignment")

		test("(1 + 1) = 2", "(anonymous): Line 1:2 Invalid left-hand side in assignment")

		test("1++", "(anonymous): Line 1:2 Invalid left-hand side in assignment")

		test("1--", "(anonymous): Line 1:2 Invalid left-hand side in assignment")

		test("--1", "(anonymous): Line 1:1 Invalid left-hand side in assignment")

		test("for((1 + 1) in abc) def();", "(anonymous): Line 1:1 Invalid left-hand side in for-in or for-of")

		test("[", "(anonymous): Line 1:2 Unexpected end of input")

		test("[,", "(anonymous): Line 1:3 Unexpected end of input")

		test("1 + {", "(anonymous): Line 1:6 Unexpected end of input")

		test("1 + { abc:abc", "(anonymous): Line 1:14 Unexpected end of input")

		test("1 + { abc:abc,", "(anonymous): Line 1:15 Unexpected end of input")

		test("var abc = /\n/", "(anonymous): Line 1:11 Invalid regular expression: missing /")

		test("var abc = \"\n", "(anonymous): Line 1:11 Unexpected token ILLEGAL")

		test("var if = 0", "(anonymous): Line 1:5 Unexpected token if")

		test("abc + 0 = 1", "(anonymous): Line 1:1 Invalid left-hand side in assignment")

		test("+abc = 1", "(anonymous): Line 1:1 Invalid left-hand side in assignment")

		test("1 + (", "(anonymous): Line 1:6 Unexpected end of input")

		test("\n\n\n{", "(anonymous): Line 4:2 Unexpected end of input")

		test("\n/* Some multiline\ncomment */\n)", "(anonymous): Line 4:1 Unexpected token )")

		test("+1 ** 2", "(anonymous): Line 1:4 Unary operator used immediately before exponentiation expression. Parenthesis must be used to disambiguate operator precedence")
		test("typeof 1 ** 2", "(anonymous): Line 1:10 Unary operator used immediately before exponentiation expression. Parenthesis must be used to disambiguate operator precedence")

		// TODO
		//{ set 1 }
		//{ get 2 }
		//({ set: s(if) { } })
		//({ set s(.) { } })
		//({ set: s() { } })
		//({ set: s(a, b) { } })
		//({ get: g(d) { } })
		//({ get i() { }, i: 42 })
		//({ i: 42, get i() { } })
		//({ set i(x) { }, i: 42 })
		//({ i: 42, set i(x) { } })
		//({ get i() { }, get i() { } })
		//({ set i(x) { }, set i(x) { } })

		test("function abc(if) {}", "(anonymous): Line 1:14 Unexpected token if")

		test("function abc(true) {}", "(anonymous): Line 1:14 Unexpected token true")

		test("function abc(false) {}", "(anonymous): Line 1:14 Unexpected token false")

		test("function abc(null) {}", "(anonymous): Line 1:14 Unexpected token null")

		test("function null() {}", "(anonymous): Line 1:10 Unexpected token null")

		test("function true() {}", "(anonymous): Line 1:10 Unexpected token true")

		test("function false() {}", "(anonymous): Line 1:10 Unexpected token false")

		test("function if() {}", "(anonymous): Line 1:10 Unexpected token if")

		test("a b;", "(anonymous): Line 1:3 Unexpected identifier")

		test("if.a", "(anonymous): Line 1:3 Unexpected token .")

		test("a if", "(anonymous): Line 1:3 Unexpected token if")

		test("a class", "(anonymous): Line 1:3 Unexpected token class")

		test("break\n", "(anonymous): Line 1:1 Illegal break statement")

		test("break 1;", "(anonymous): Line 1:7 Unexpected number")

		test("for (;;) { break 1; }", "(anonymous): Line 1:18 Unexpected number")

		test("continue\n", "(anonymous): Line 1:1 Illegal continue statement")

		test("continue 1;", "(anonymous): Line 1:10 Unexpected number")

		test("for (;;) { continue 1; }", "(anonymous): Line 1:21 Unexpected number")

		test("throw", "(anonymous): Line 1:1 Unexpected end of input")

		test("throw;", "(anonymous): Line 1:6 Unexpected token ;")

		test("throw \n", "(anonymous): Line 1:1 Unexpected end of input")

		test("for (var abc, def in {});", "(anonymous): Line 1:19 Unexpected token in")

		test("for ((abc in {});;);", nil)

		test("for ((abc in {}));", "(anonymous): Line 1:17 Unexpected token )")

		test("for (+abc in {});", "(anonymous): Line 1:1 Invalid left-hand side in for-in or for-of")

		test("if (false)", "(anonymous): Line 1:11 Unexpected end of input")

		test("if (false) abc(); else", "(anonymous): Line 1:23 Unexpected end of input")

		test("do", "(anonymous): Line 1:3 Unexpected end of input")

		test("while (false)", "(anonymous): Line 1:14 Unexpected end of input")

		test("for (;;)", "(anonymous): Line 1:9 Unexpected end of input")

		test("with (abc)", "(anonymous): Line 1:11 Unexpected end of input")

		test("try {}", "(anonymous): Line 1:1 Missing catch or finally after try")

		test("try {} catch () {}", "(anonymous): Line 1:15 Unexpected token )")

		test("\u203f = 1", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		// TODO
		// const x = 12, y;
		// const x, y = 12;
		// const x;
		// if(true) let a = 1;
		// if(true) const  a = 1;

		test(`new abc()."def"`, "(anonymous): Line 1:11 Unexpected string")

		test("/*", "(anonymous): Line 1:3 Unexpected end of input")

		test("/**", "(anonymous): Line 1:4 Unexpected end of input")

		test("/*\n\n\n", "(anonymous): Line 4:1 Unexpected end of input")

		test("/*\n\n\n*", "(anonymous): Line 4:2 Unexpected end of input")

		test("/*abc", "(anonymous): Line 1:6 Unexpected end of input")

		test("/*abc  *", "(anonymous): Line 1:9 Unexpected end of input")

		test("\n]", "(anonymous): Line 2:1 Unexpected token ]")

		test("\r\n]", "(anonymous): Line 2:1 Unexpected token ]")

		test("\n\r]", "(anonymous): Line 3:1 Unexpected token ]")

		test("//\r\n]", "(anonymous): Line 2:1 Unexpected token ]")

		test("//\n\r]", "(anonymous): Line 3:1 Unexpected token ]")

		test("/abc\\\n/", "(anonymous): Line 1:1 Invalid regular expression: missing /")

		test("//\r \n]", "(anonymous): Line 3:1 Unexpected token ]")

		test("/*\r\n*/]", "(anonymous): Line 2:3 Unexpected token ]")

		test("/*\r \n*/]", "(anonymous): Line 3:3 Unexpected token ]")

		test("\\\\", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("\\u005c", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("\\abc", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("\\u0000", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("\\u200c = []", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("\\u200D = []", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test(`"\`, "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test(`"\u`, "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("return", "(anonymous): Line 1:1 Illegal return statement")

		test("continue", "(anonymous): Line 1:1 Illegal continue statement")

		test("break", "(anonymous): Line 1:1 Illegal break statement")

		test("switch (abc) { default: continue; }", "(anonymous): Line 1:25 Illegal continue statement")

		test("do { abc } *", "(anonymous): Line 1:12 Unexpected token *")

		test("while (true) { break abc; }", "(anonymous): Line 1:16 Undefined label 'abc'")

		test("while (true) { continue abc; }", "(anonymous): Line 1:16 Undefined label 'abc'")

		test("abc: while (true) { (function(){ break abc; }); }", "(anonymous): Line 1:34 Undefined label 'abc'")

		test("abc: while (true) { (function(){ abc: break abc; }); }", nil)

		test("abc: while (true) { (function(){ continue abc; }); }", "(anonymous): Line 1:34 Undefined label 'abc'")

		test(`abc: if (0) break abc; else {}`, nil)

		test(`abc: if (0) { break abc; } else {}`, nil)

		test(`abc: if (0) { break abc } else {}`, nil)

		test("abc: while (true) { abc: while (true) {} }", "(anonymous): Line 1:21 Label 'abc' already exists")

		test(`if(0) { do { } while(0) } else { do { } while(0) }`, nil)

		test(`if(0) do { } while(0); else do { } while(0)`, nil)

		test("_: _: while (true) {]", "(anonymous): Line 1:4 Label '_' already exists")

		test("_:\n_:\nwhile (true) {]", "(anonymous): Line 2:1 Label '_' already exists")

		test("_:\n   _:\nwhile (true) {]", "(anonymous): Line 2:4 Label '_' already exists")

		test("function(){}", "(anonymous): Line 1:9 Unexpected token (")

		test("\n/*/", "(anonymous): Line 2:4 Unexpected end of input")

		test("/*/.source", "(anonymous): Line 1:11 Unexpected end of input")

		test("var class", "(anonymous): Line 1:5 Unexpected token class")

		test("var if", "(anonymous): Line 1:5 Unexpected token if")

		test("object Object", "(anonymous): Line 1:8 Unexpected identifier")

		test("[object Object]", "(anonymous): Line 1:9 Unexpected identifier")

		test("\\u0xyz", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test(`for (var abc, def in {}) {}`, "(anonymous): Line 1:19 Unexpected token in")

		test(`for (abc, def in {}) {}`, "(anonymous): Line 1:1 Invalid left-hand side in for-in or for-of")

		test(`for (var abc=def, ghi=("abc" in {}); true;) {}`, nil)

		{
			// Semicolon insertion

			test("this\nif (1);", nil)

			test("while (1) { break\nif (1); }", nil)

			test("throw\nif (1);", "(anonymous): Line 1:1 Illegal newline after throw")

			test("(function(){ return\nif (1); })", nil)

			test("while (1) { continue\nif (1); }", nil)

			test("debugger\nif (1);", nil)
		}

		{ // Reserved words

			test("class", "(anonymous): Line 1:6 Unexpected end of input")
			test("abc.class = 1", nil)
			test("var class;", "(anonymous): Line 1:5 Unexpected token class")

			test("const", "(anonymous): Line 1:6 Unexpected end of input")
			test("abc.const = 1", nil)
			test("var const;", "(anonymous): Line 1:5 Unexpected token const")

			test("enum", "(anonymous): Line 1:1 Unexpected reserved word")
			test("abc.enum = 1", nil)
			test("var enum;", "(anonymous): Line 1:5 Unexpected reserved word")

			test("export", "(anonymous): Line 1:1 Unexpected reserved word")
			test("abc.export = 1", nil)
			test("var export;", "(anonymous): Line 1:5 Unexpected reserved word")

			test("extends", "(anonymous): Line 1:1 Unexpected token extends")
			test("abc.extends = 1", nil)
			test("var extends;", "(anonymous): Line 1:5 Unexpected token extends")

			test("import", "(anonymous): Line 1:1 Unexpected reserved word")
			test("abc.import = 1", nil)
			test("var import;", "(anonymous): Line 1:5 Unexpected reserved word")

			test("super", "(anonymous): Line 1:1 'super' keyword unexpected here")
			test("abc.super = 1", nil)
			test("var super;", "(anonymous): Line 1:5 Unexpected token super")
			test(`
			obj = {
			  aaa: 1
			  bbb: "string"
			};`, "(anonymous): Line 4:6 Unexpected identifier")
			test("{}", nil)
			test("{a: 1}", nil)
			test("{a: 1,}", "(anonymous): Line 1:7 Unexpected token }")
			test("{a: 1, b: 2}", "(anonymous): Line 1:9 Unexpected token :")
			test("{a: 1, b: 2,}", "(anonymous): Line 1:9 Unexpected token :")
			test(`let f = () => new import('');`, "(anonymous): Line 1:19 Unexpected reserved word")

		}

		{ // Reserved words (strict)

			test(`implements`, nil)
			test(`abc.implements = 1`, nil)
			test(`var implements;`, nil)

			test(`interface`, nil)
			test(`abc.interface = 1`, nil)
			test(`var interface;`, nil)

			test(`let`, nil)
			test(`abc.let = 1`, nil)
			test(`var let;`, nil)

			test(`package`, nil)
			test(`abc.package = 1`, nil)
			test(`var package;`, nil)

			test(`private`, nil)
			test(`abc.private = 1`, nil)
			test(`var private;`, nil)

			test(`protected`, nil)
			test(`abc.protected = 1`, nil)
			test(`var protected;`, nil)

			test(`public`, nil)
			test(`abc.public = 1`, nil)
			test(`var public;`, nil)

			test(`static`, nil)
			test(`abc.static = 1`, nil)
			test(`var static;`, nil)

			test(`yield`, nil)
			test(`abc.yield = 1`, nil)
			test(`var yield;`, nil)
		}
		test(`0, { get a(param = null) {} };`, "(anonymous): Line 1:11 Getter must not have any formal parameters.")
		test(`let{f(`, "(anonymous): Line 1:7 Unexpected end of input")
		test("`", "(anonymous): Line 1:2 Unexpected end of input")
		test(" `", "(anonymous): Line 1:3 Unexpected end of input")
		test("` ", "(anonymous): Line 1:3 Unexpected end of input")
		test(`var{..(`, "(anonymous): Line 1:7 Unexpected token ILLEGAL")
		test(`var{get..(`, "(anonymous): Line 1:10 Unexpected token ILLEGAL")
		test(`var{set..(`, "(anonymous): Line 1:10 Unexpected token ILLEGAL")
		test(`(0 ?? 0 || true)`, "(anonymous): Line 1:9 Logical expressions and coalesce expressions cannot be mixed. Wrap either by parentheses")
		test(`(a || b ?? c)`, "(anonymous): Line 1:9 Logical expressions and coalesce expressions cannot be mixed. Wrap either by parentheses")
		test(`2 ?? 2 && 3 + 3`, "(anonymous): Line 1:3 Logical expressions and coalesce expressions cannot be mixed. Wrap either by parentheses")
		test(`
		class C {
            st\u0061tic m() {}
		}
		`, "(anonymous): Line 3:25 Unexpected identifier")
	})
}

func TestParser(t *testing.T) {
	tt(t, func() {
		test := func(source string, chk interface{}) *ast.Program {
			_, program, err := testParse(source)
			is(firstErr(err), chk)
			return program
		}
		test(`new (() => {});`, nil)

		test(`
            abc
            --
            []
        `, "(anonymous): Line 3:13 Invalid left-hand side in assignment")

		test(`
            abc--
            []
        `, nil)

		test("1\n[]\n", "(anonymous): Line 2:2 Unexpected token ]")

		test(`
            function abc() {
            }
            abc()
        `, nil)

		test("", nil)

		test("//", nil)

		test("/* */", nil)

		test("/** **/", nil)

		test("/*****/", nil)

		test("/*", "(anonymous): Line 1:3 Unexpected end of input")

		test("#", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("/**/#", "(anonymous): Line 1:5 Unexpected token ILLEGAL")

		test("new +", "(anonymous): Line 1:5 Unexpected token +")

		program := test(";", nil)
		is(len(program.Body), 1)
		is(program.Body[0].(*ast.EmptyStatement).Semicolon, file.Idx(1))

		program = test(";;", nil)
		is(len(program.Body), 2)
		is(program.Body[0].(*ast.EmptyStatement).Semicolon, file.Idx(1))
		is(program.Body[1].(*ast.EmptyStatement).Semicolon, file.Idx(2))

		program = test("1.2", nil)
		is(len(program.Body), 1)
		is(program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.NumberLiteral).Literal, "1.2")

		program = test("/* */1.2", nil)
		is(len(program.Body), 1)
		is(program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.NumberLiteral).Literal, "1.2")

		program = test("\n", nil)
		is(len(program.Body), 0)

		test(`
            if (0) {
                abc = 0
            }
            else abc = 0
        `, nil)

		test("if (0) abc = 0 else abc = 0", "(anonymous): Line 1:16 Unexpected token else")

		test(`
            if (0) {
                abc = 0
            } else abc = 0
        `, nil)

		test(`
            if (0) {
                abc = 1
            } else {
            }
        `, nil)

		test(`
            do {
            } while (true)
        `, nil)

		test(`
            try {
            } finally {
            }
        `, nil)

		test(`
            try {
            } catch (abc) {
            } finally {
            }
        `, nil)

		test(`
            try {
            }
            catch (abc) {
            }
            finally {
            }
        `, nil)

		test(`try {} catch (abc) {} finally {}`, nil)

		test("try {} catch {}", nil)

		test(`
            do {
                do {
                } while (0)
            } while (0)
        `, nil)

		test(`
            (function(){
                try {
                    if (
                        1
                    ) {
                        return 1
                    }
                    return 0
                } finally {
                }
            })()
        `, nil)

		test("abc = ''\ndef", nil)

		test("abc = 1\ndef", nil)

		test("abc = Math\ndef", nil)

		test(`"\'"`, nil)

		test(`
            abc = function(){
            }
            abc = 0
        `, nil)

		test("abc.null = 0", nil)

		test("0x41", nil)

		test(`"\d"`, nil)

		test(`(function(){return this})`, nil)

		test(`
            Object.defineProperty(Array.prototype, "0", {
                value: 100,
                writable: false,
                configurable: true
            });
            abc = [101];
            abc.hasOwnProperty("0") && abc[0] === 101;
        `, nil)

		test(`new abc()`, nil)
		test(`new {}`, nil)

		test(`
            limit = 4
            result = 0
            while (limit) {
                limit = limit - 1
                if (limit) {
                }
                else {
                    break
                }
                result = result + 1
            }
        `, nil)

		test(`
            while (0) {
                if (0) {
                    continue
                }
            }
        `, nil)

		test("var \u0061\u0062\u0063 = 0", nil)

		// 7_3_1
		test("var test7_3_1\nabc = 66;", nil)
		test("var test7_3_1\u2028abc = 66;", nil)

		// 7_3_3
		test("//\u2028 =;", "(anonymous): Line 2:2 Unexpected token =")

		// 7_3_10
		test("var abc = \u2029;", "(anonymous): Line 2:1 Unexpected token ;")
		test("var abc = \\u2029;", "(anonymous): Line 1:11 Unexpected token ILLEGAL")
		test("var \\u0061\\u0062\\u0063 = 0;", nil)

		test("'", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		test("'\nstr\ning\n'", "(anonymous): Line 1:1 Unexpected token ILLEGAL")

		// S7.6_A4.3_T1
		test(`var $\u0030 = 0;`, nil)

		// S7.6.1.1_A1.1
		test(`switch = 1`, "(anonymous): Line 1:8 Unexpected token =")

		// S7.8.3_A2.1_T1
		test(`.0 === 0.0`, nil)

		// 7.8.5-1
		test("var regExp = /\\\rn/;", "(anonymous): Line 1:14 Invalid regular expression: missing /")

		// S7.8.5_A1.1_T2
		test("var regExp = /=/;", nil)

		// S7.8.5_A1.2_T1
		test("/*/", "(anonymous): Line 1:4 Unexpected end of input")

		// Sbp_7.9_A9_T3
		test(`
            do {
            ;
            } while (false) true
        `, nil)

		// S7.9_A10_T10
		test(`
            {a:1
            } 3
        `, nil)

		test(`
            abc
            ++def
        `, nil)

		// S7.9_A5.2_T1
		test(`
            for(false;false
            ) {
            break;
            }
        `, "(anonymous): Line 3:13 Unexpected token )")

		// S7.9_A9_T8
		test(`
            do {};
            while (false)
        `, "(anonymous): Line 2:18 Unexpected token ;")

		// S8.4_A5
		test(`
            "x\0y"
        `, nil)

		// S9.3.1_A6_T1
		test(`
            10e10000
        `, nil)

		// 10.4.2-1-5
		test(`
            "abc\
            def"
        `, nil)

		test("'\\\n'", nil)

		test("'\\\r\n'", nil)

		//// 11.13.1-1-1
		test("42 = 42;", "(anonymous): Line 1:1 Invalid left-hand side in assignment")
		test("s &^= 42;", "(anonymous): Line 1:4 Unexpected token ^=")

		// S11.13.2_A4.2_T1.3
		test(`
            abc /= "1"
        `, nil)

		// 12.1-1
		test(`
            try{};catch(){}
        `, "(anonymous): Line 2:13 Missing catch or finally after try")

		// 12.1-3
		test(`
            try{};finally{}
        `, "(anonymous): Line 2:13 Missing catch or finally after try")

		// S12.6.3_A11.1_T3
		test(`
            while (true) {
                break abc;
            }
        `, "(anonymous): Line 3:17 Undefined label 'abc'")

		// S15.3_A2_T1
		test(`var x / = 1;`, "(anonymous): Line 1:7 Unexpected token /")

		test(`
            function abc() {
                if (0)
                    return;
                else {
                }
            }
        `, nil)

		test("//\u2028 var =;", "(anonymous): Line 2:6 Unexpected token =")

		test(`
            throw
            {}
        `, "(anonymous): Line 2:13 Illegal newline after throw")

		// S7.6.1.1_A1.11
		test(`
            function = 1
        `, "(anonymous): Line 2:22 Unexpected token =")

		// S7.8.3_A1.2_T1
		test(`0e1`, nil)

		test("abc = 1; abc\n++", "(anonymous): Line 2:3 Unexpected end of input")

		// ---

		test("({ get abc() {} })", nil)

		test(`for (abc.def in {}) {}`, nil)

		test(`while (true) { break }`, nil)

		test(`while (true) { continue }`, nil)

		test(`abc=/^(?:(\w+:)\/{2}(\w+(?:\.\w+)*\/?)|(.{0,2}\/{1}))?([/.]*?(?:[^?]+)?\/)?((?:[^/?]+)\.(\w+))(?:\?(\S+)?)?$/,def=/^(?:(\w+:)\/{2})|(.{0,2}\/{1})?([/.]*?(?:[^?]+)?\/?)?$/`, nil)

		test(`(function() { try {} catch (err) {} finally {} return })`, nil)

		test(`0xde0b6b3a7640080.toFixed(0)`, nil)

		test(`/[^-._0-9A-Za-z\xb7\xc0-\xd6\xd8-\xf6\xf8-\u037d\u37f-\u1fff\u200c-\u200d\u203f\u2040\u2070-\u218f]/`, nil)

		test(`/[\u0000-\u0008\u000B-\u000C\u000E-\u001F\uD800-\uDFFF\uFFFE-\uFFFF]/`, nil)

		test("var abc = 1;\ufeff", nil)

		test("\ufeff/* var abc = 1; */", nil)

		test(`if (-0x8000000000000000<=abc&&abc<=0x8000000000000000) {}`, nil)

		test(`(function(){debugger;return this;})`, nil)

		test(`

        `, nil)

		test(`
            var abc = ""
            debugger
        `, nil)

		test(`
            var abc = /\[\]$/
            debugger
        `, nil)

		test(`
            var abc = 1 /
                2
            debugger
        `, nil)

		test("'ё\\\u2029'", nil)

		test(`[a, b] = [1, 2]`, nil)
		test(`({"a b": {}} = {})`, nil)

		test(`ref = (a, b = 39,) => {
		};`, nil)
		test(`(a,) => {}`, nil)

		test(`2 ?? (2 && 3) + 3`, nil)
		test(`(2 ?? 2) && 3 + 3`, nil)
		program = test(`a ?? b ?? c`, nil)
		is(len(program.Body), 1)
		is(program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.BinaryExpression).Right.(*ast.Identifier).Name, "c")

		program = test(`
		class C {
			a
			b
			#c
			m() {
				return this.#c;
			}
		}
		`, nil)
		is(len(program.Body), 1)

		{
			program := test(`(-2)**53`, nil)
			st := program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.BinaryExpression)
			is(st.Operator, token.EXPONENT)
			left := st.Left.(*ast.UnaryExpression)
			is(left.Operator, token.MINUS)
			op1 := left.Operand.(*ast.NumberLiteral)
			is(op1.Literal, "2")

			right := st.Right.(*ast.NumberLiteral)
			is(right.Literal, "53")
		}

	})
}

func TestParseDestruct(t *testing.T) {
	parser := newParser("", `({a: (a.b), ...spread,} = {})`)
	prg, err := parser.parse()
	if err != nil {
		t.Fatal(err)
	}
	_ = prg
}

func Test_parseStringLiteral(t *testing.T) {
	tt(t, func() {
		test := func(have string, want unistring.String) {
			parser := newParser("", have)
			parser.read()
			parser.read()
			_, res, err := parser.scanString(0, true)
			is(err, "")
			is(res, want)
		}

		test(`""`, "")
		test(`/=/`, "=")

		test("'1(\\\\d+)'", "1(\\d+)")

		test("'\\u2029'", "\u2029")

		test("'abc\\uFFFFabc'", "abc\uFFFFabc")

		test("'[First line \\\nSecond line \\\n Third line\\\n.     ]'",
			"[First line Second line  Third line.     ]")

		test("'\\u007a\\x79\\u000a\\x78'", "zy\nx")

		// S7.8.4_A4.2_T3
		test("'\\a'", "a")
		test("'\u0410'", "\u0410")

		// S7.8.4_A5.1_T1
		test("'\\0'", "\u0000")

		// S8.4_A5
		test("'\u0000'", "\u0000")

		// 15.5.4.20
		test("\"'abc'\\\n'def'\"", "'abc''def'")

		// 15.5.4.20-4-1
		test("\"'abc'\\\r\n'def'\"", "'abc''def'")

		// Octal
		test("'\\0'", "\000")
		test("'\\00'", "\000")
		test("'\\000'", "\000")
		test("'\\09'", "\0009")
		test("'\\009'", "\0009")
		test("'\\0009'", "\0009")
		test("'\\1'", "\001")
		test("'\\01'", "\001")
		test("'\\001'", "\001")
		test("'\\0011'", "\0011")
		test("'\\1abc'", "\001abc")

		test("'\\\u4e16'", "\u4e16")

		// err
		test = func(have string, want unistring.String) {
			parser := newParser("", have)
			parser.read()
			parser.read()
			_, res, err := parser.scanString(0, true)
			is(err, want)
			is(res, "")
		}

		test(`"\u"`, `invalid escape: \u: len("") != 4`)
		test(`"\u0"`, `invalid escape: \u: len("0") != 4`)
		test(`"\u00"`, `invalid escape: \u: len("00") != 4`)
		test(`"\u000"`, `invalid escape: \u: len("000") != 4`)

		test(`"\x"`, `invalid escape: \x: len("") != 2`)
		test(`"\x0"`, `invalid escape: \x: len("0") != 2`)
	})
}

func Test_parseNumberLiteral(t *testing.T) {
	tt(t, func() {
		test := func(input string, expect interface{}) {
			result, err := parseNumberLiteral(input)
			is(err, nil)
			is(result, expect)
		}

		test("0", 0)

		test("0x8000000000000000", float64(9.223372036854776e+18))

		test("1n", big.NewInt(1))

		test("-1n", big.NewInt(-1))

		test("0x23n", big.NewInt(35))

		test("0xabcdef01n", big.NewInt(2882400001))

		var n big.Int
		n.SetString("0xabcdef0123456789abcdef0123", 0)
		test("0xabcdef0123456789abcdef0123n", &n)
	})
}

func TestPosition(t *testing.T) {
	tt(t, func() {
		parser := newParser("", "// Lorem ipsum")

		// Out of range, idx0 (error condition)
		is(parser.slice(0, 1), "")
		is(parser.slice(0, 10), "")

		// Out of range, idx1 (error condition)
		is(parser.slice(1, 128), "")

		is(parser.str[0:0], "")
		is(parser.slice(1, 1), "")

		is(parser.str[0:1], "/")
		is(parser.slice(1, 2), "/")

		is(parser.str[0:14], "// Lorem ipsum")
		is(parser.slice(1, 15), "// Lorem ipsum")

		parser = newParser("", "(function(){ return 0; })")
		program, err := parser.parse()
		is(err, nil)

		var node ast.Node
		node = program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
		is(node.Idx0(), file.Idx(2))
		is(node.Idx1(), file.Idx(25))
		is(parser.slice(node.Idx0(), node.Idx1()), "function(){ return 0; }")
		is(parser.slice(node.Idx0(), node.Idx1()+1), "function(){ return 0; })")
		is(parser.slice(node.Idx0(), node.Idx1()+2), "")
		is(node.(*ast.FunctionLiteral).Source, "function(){ return 0; }")

		node = program
		is(node.Idx0(), file.Idx(2))
		is(node.Idx1(), file.Idx(25))
		is(parser.slice(node.Idx0(), node.Idx1()), "function(){ return 0; }")

		parser = newParser("", "(function(){ return abc; })")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
		is(node.(*ast.FunctionLiteral).Source, "function(){ return abc; }")
		node = program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral).Body.List[0].(*ast.ReturnStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "return abc")

		parser = newParser("", "(function(){ return; })")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral).Body.List[0].(*ast.ReturnStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "return")

		parser = newParser("", "true ? 1 : 2")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.ConditionalExpression)
		is(parser.slice(node.Idx0(), node.Idx1()), "true ? 1 : 2")

		parser = newParser("", "a++")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.UnaryExpression)
		is(parser.slice(node.Idx0(), node.Idx1()), "a++")

		parser = newParser("", "++a")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.ExpressionStatement).Expression.(*ast.UnaryExpression)
		is(parser.slice(node.Idx0(), node.Idx1()), "++a")

		parser = newParser("", "xyz: for (i = 0; i < 10; i++) { if (i == 5) continue xyz; }")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.LabelledStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "xyz: for (i = 0; i < 10; i++) { if (i == 5) continue xyz; }")
		node = program.Body[0].(*ast.LabelledStatement).Statement.(*ast.ForStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "for (i = 0; i < 10; i++) { if (i == 5) continue xyz; }")
		block := program.Body[0].(*ast.LabelledStatement).Statement.(*ast.ForStatement).Body.(*ast.BlockStatement)
		node = block.List[0].(*ast.IfStatement).Consequent.(*ast.BranchStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "continue xyz")

		parser = newParser("", "for (p in o) { break; }")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.ForInStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "for (p in o) { break; }")
		node = program.Body[0].(*ast.ForInStatement).Body.(*ast.BlockStatement).List[0].(*ast.BranchStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "break")

		parser = newParser("", "while (i < 10) { i++; }")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.WhileStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "while (i < 10) { i++; }")

		parser = newParser("", "do { i++; } while (i < 10 )")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.DoWhileStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "do { i++; } while (i < 10 )")

		parser = newParser("", "with (1) {}")
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.WithStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), "with (1) {}")

		parser = newParser("", `switch (a) {
	case 1: x--;
	case 2:
	default: x++;
}`)
		program, err = parser.parse()
		is(err, nil)
		node = program.Body[0].(*ast.SwitchStatement)
		is(parser.slice(node.Idx0(), node.Idx1()), `switch (a) {
	case 1: x--;
	case 2:
	default: x++;
}`)
	})
}

func TestExtractSourceMapLine(t *testing.T) {
	tt(t, func() {
		is(extractSourceMapLine(""), "")
		is(extractSourceMapLine("\n"), "")
		is(extractSourceMapLine(" "), "")
		is(extractSourceMapLine("1\n2\n3\n4\n"), "")

		src := `"use strict";
var x = {};
//# sourceMappingURL=delme.js.map`
		modSrc := `(function(exports, require, module) {` + src + `
})`
		is(extractSourceMapLine(modSrc), "//# sourceMappingURL=delme.js.map")
		is(extractSourceMapLine(modSrc+"\n\n\n\n"), "//# sourceMappingURL=delme.js.map")
	})
}

func TestSourceMapOptions(t *testing.T) {
	tt(t, func() {
		count := 0
		requestedPath := ""
		loader := func(p string) ([]byte, error) {
			count++
			requestedPath = p
			return nil, nil
		}
		src := `"use strict";
var x = {};
//# sourceMappingURL=delme.js.map`
		_, err := ParseFile(nil, "delme.js", src, 0, WithSourceMapLoader(loader))
		is(err, nil)
		is(count, 1)
		is(requestedPath, "delme.js.map")

		count = 0
		_, err = ParseFile(nil, "", src, 0, WithSourceMapLoader(loader))
		is(err, nil)
		is(count, 1)
		is(requestedPath, "delme.js.map")

		count = 0
		_, err = ParseFile(nil, "delme.js", src, 0, WithDisableSourceMaps)
		is(err, nil)
		is(count, 0)

		_, err = ParseFile(nil, "/home/user/src/delme.js", src, 0, WithSourceMapLoader(loader))
		is(err, nil)
		is(count, 1)
		is(requestedPath, "/home/user/src/delme.js.map")

		count = 0
		_, err = ParseFile(nil, "https://site.com/delme.js", src, 0, WithSourceMapLoader(loader))
		is(err, nil)
		is(count, 1)
		is(requestedPath, "https://site.com/delme.js.map")
	})
}

func TestParseTemplateCharacters(t *testing.T) {
	parser := newParser("", "`test\\\r\\\n${a}`")
	parser.next()
	if parser.token != token.BACKTICK {
		t.Fatalf("Token: %s", parser.token)
	}
	checkParseTemplateChars := func(expectedLiteral string, expectedParsed unistring.String, expectedFinished, expectParseErr, expectErr bool) {
		literal, parsed, finished, parseErr, err := parser.parseTemplateCharacters()
		if err != "" != expectErr {
			t.Fatal(err)
		}
		if literal != expectedLiteral {
			t.Fatalf("Literal: %q", literal)
		}
		if parsed != expectedParsed {
			t.Fatalf("Parsed: %q", parsed)
		}
		if finished != expectedFinished {
			t.Fatal(finished)
		}
		if parseErr != "" != expectParseErr {
			t.Fatalf("parseErr: %v", parseErr)
		}
	}
	checkParseTemplateChars("test\\\n\\\n", "test", false, false, false)
	parser.next()
	parser.expect(token.IDENTIFIER)
	if len(parser.errors) > 0 {
		t.Fatal(parser.errors)
	}
	if parser.token != token.RIGHT_BRACE {
		t.Fatal("Expected }")
	}
	if len(parser.errors) > 0 {
		t.Fatal(parser.errors)
	}
	checkParseTemplateChars("", "", true, false, false)
	if parser.chr != -1 {
		t.Fatal("Expected EOF")
	}
}

func TestParseTemplateLiteral(t *testing.T) {
	parser := newParser("", "f()\n`test${a}`")
	prg, err := parser.parse()
	if err != nil {
		t.Fatal(err)
	}
	if st, ok := prg.Body[0].(*ast.ExpressionStatement); ok {
		if expr, ok := st.Expression.(*ast.TemplateLiteral); ok {
			if expr.Tag == nil {
				t.Fatal("tag is nil")
			}
			if idx0 := expr.Tag.Idx0(); idx0 != 1 {
				t.Fatalf("Tag.Idx0(): %d", idx0)
			}
			if expr.OpenQuote != 5 {
				t.Fatalf("OpenQuote: %d", expr.OpenQuote)
			}
			if expr.CloseQuote != 14 {
				t.Fatalf("CloseQuote: %d", expr.CloseQuote)
			}
			if l := len(expr.Elements); l != 2 {
				t.Fatalf("len elements: %d", l)
			}
			if l := len(expr.Expressions); l != 1 {
				t.Fatalf("len expressions: %d", l)
			}
		} else {
			t.Fatal(st)
		}
	} else {
		t.Fatal(prg.Body[0])
	}
}

func TestParseTemplateLiteralWithTail(t *testing.T) {
	parser := newParser("", "f()\n`test${a}tail` ")
	prg, err := parser.parse()
	if err != nil {
		t.Fatal(err)
	}
	if st, ok := prg.Body[0].(*ast.ExpressionStatement); ok {
		if expr, ok := st.Expression.(*ast.TemplateLiteral); ok {
			if expr.CloseQuote != 18 {
				t.Fatalf("CloseQuote: %d", expr.CloseQuote)
			}
		} else {
			t.Fatal(st)
		}
	} else {
		t.Fatal(prg.Body[0])
	}
}


func TestParseModuleDeclarations(t *testing.T) {
	tests := []struct {
		source string
		check  func(*testing.T, ast.Statement)
	}{
		{
			source: `import "./side-effect.js";`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ImportDeclaration)
				if !ok { t.Fatalf("statement type = %T, want *ast.ImportDeclaration", statement) }
				if node.Source == nil || string(node.Source.Value) != "./side-effect.js" { t.Fatalf("source = %#v", node.Source) }
				if node.Idx0() != node.Import || node.Idx1() <= node.Idx0() { t.Fatalf("invalid source range: %d..%d", node.Idx0(), node.Idx1()) }
			},
		},
		{
			source: `import main, * as namespace from "./combined.js";`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ImportDeclaration)
				if !ok { t.Fatalf("statement type = %T", statement) }
				if node.Default == nil || string(node.Default.Name) != "main" { t.Fatalf("default import = %#v", node.Default) }
				if node.Namespace == nil || string(node.Namespace.Name) != "namespace" { t.Fatalf("namespace import = %#v", node.Namespace) }
				if node.Source == nil || string(node.Source.Value) != "./combined.js" { t.Fatalf("source = %#v", node.Source) }
			},
		},
		{
			source: `import { value, other as alias } from "./named.js";`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ImportDeclaration)
				if !ok { t.Fatalf("statement type = %T", statement) }
				if len(node.Named) != 2 { t.Fatalf("named specifiers = %d, want 2", len(node.Named)) }
				if string(node.Named[0].Imported.Name) != "value" || string(node.Named[0].Local.Name) != "value" { t.Fatalf("first specifier = %#v", node.Named[0]) }
				if string(node.Named[1].Imported.Name) != "other" || string(node.Named[1].Local.Name) != "alias" { t.Fatalf("second specifier = %#v", node.Named[1]) }
			},
		},
		{
			source: `import { default as fallback } from "./default.js";`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ImportDeclaration)
				if !ok || len(node.Named) != 1 || string(node.Named[0].Imported.Name) != "default" || string(node.Named[0].Local.Name) != "fallback" {
					t.Fatalf("default named import = %#v", statement)
				}
			},
		},
		{
			source: `import { class as classAlias, default as defaultAlias } from "./keyword-names.js";`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ImportDeclaration)
				if !ok || len(node.Named) != 2 {
					t.Fatalf("keyword named imports = %#v", statement)
				}
				if string(node.Named[0].Imported.Name) != "class" || string(node.Named[0].Local.Name) != "classAlias" {
					t.Fatalf("keyword import alias 0 = %#v", node.Named[0])
				}
				if string(node.Named[1].Imported.Name) != "default" || string(node.Named[1].Local.Name) != "defaultAlias" {
					t.Fatalf("keyword import alias 1 = %#v", node.Named[1])
				}
			},
		},
		{
			source: `export * from "./all.js";`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok { t.Fatalf("statement type = %T", statement) }
				if !node.All || node.Source == nil || string(node.Source.Value) != "./all.js" { t.Fatalf("export-all = %#v", node) }
			},
		},
		{
			source: `export * as publicAPI from "./namespace.js";`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.All || node.Namespace == nil || string(node.Namespace.Name) != "publicAPI" || node.Source == nil || string(node.Source.Value) != "./namespace.js" {
					t.Fatalf("namespace re-export = %#v", statement)
				}
			},
		},
		{
			source: `export { local as publicName };`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok { t.Fatalf("statement type = %T", statement) }
				if len(node.Specifiers) != 1 || string(node.Specifiers[0].Local.Name) != "local" || string(node.Specifiers[0].Export.Name) != "publicName" { t.Fatalf("specifiers = %#v", node.Specifiers) }
			},
		},
		{
			source: `export { local as default };`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || len(node.Specifiers) != 1 || string(node.Specifiers[0].Export.Name) != "default" {
					t.Fatalf("default export name = %#v", statement)
				}
			},
		},
		{
			source: `export { classAlias as class, defaultAlias as default };`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || len(node.Specifiers) != 2 {
					t.Fatalf("keyword export aliases = %#v", statement)
				}
				if string(node.Specifiers[0].Local.Name) != "classAlias" || string(node.Specifiers[0].Export.Name) != "class" {
					t.Fatalf("keyword export alias 0 = %#v", node.Specifiers[0])
				}
				if string(node.Specifiers[1].Local.Name) != "defaultAlias" || string(node.Specifiers[1].Export.Name) != "default" {
					t.Fatalf("keyword export alias 1 = %#v", node.Specifiers[1])
				}
			},
		},
		{
			source: `export default async (value) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default { t.Fatalf("default async arrow export = %#v", statement) }
				expression, ok := node.Declaration.(*ast.ExpressionStatement)
				if !ok { t.Fatalf("async arrow declaration = %T", node.Declaration) }
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || !arrow.Async { t.Fatalf("async arrow expression = %#v", expression.Expression) }
				if _, ok := arrow.Body.(*ast.ExpressionBody); !ok { t.Fatalf("async arrow body = %T", arrow.Body) }
			},
		},
		{
			source: `export default async value => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default { t.Fatalf("default async concise arrow export = %#v", statement) }
				expression, ok := node.Declaration.(*ast.ExpressionStatement)
				if !ok { t.Fatalf("async concise arrow declaration = %T", node.Declaration) }
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || !arrow.Async { t.Fatalf("async concise arrow expression = %#v", expression.Expression) }
				if _, ok := arrow.Body.(*ast.ExpressionBody); !ok { t.Fatalf("async concise arrow body = %T", arrow.Body) }
			},
		},
		{
			source: `export default async (value) => { await value; }`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default { t.Fatalf("default async block arrow export = %#v", statement) }
				expression, ok := node.Declaration.(*ast.ExpressionStatement)
				if !ok { t.Fatalf("async block arrow declaration = %T", node.Declaration) }
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || !arrow.Async { t.Fatalf("async block arrow expression = %#v", expression.Expression) }
				if _, ok := arrow.Body.(*ast.BlockStatement); !ok { t.Fatalf("async block arrow body = %T", arrow.Body) }
			},
		},
		{
			source: `export default async value => await value;`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default { t.Fatalf("default async await arrow export = %#v", statement) }
				expression, ok := node.Declaration.(*ast.ExpressionStatement)
				if !ok { t.Fatalf("async await arrow declaration = %T", node.Declaration) }
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || !arrow.Async { t.Fatalf("async await arrow expression = %#v", expression.Expression) }
				body, ok := arrow.Body.(*ast.ExpressionBody)
				if !ok { t.Fatalf("async await arrow body = %T", arrow.Body) }
				if _, ok := body.Expression.(*ast.AwaitExpression); !ok { t.Fatalf("async arrow body expression = %T", body.Expression) }
			},
		},
		{
			source: `export default async (first, ...rest) => await first;`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default { t.Fatalf("default async rest arrow export = %#v", statement) }
				expression, ok := node.Declaration.(*ast.ExpressionStatement)
				if !ok { t.Fatalf("async rest arrow declaration = %T", node.Declaration) }
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || !arrow.Async { t.Fatalf("async rest arrow expression = %#v", expression.Expression) }
				if arrow.ParameterList == nil || len(arrow.ParameterList.List) != 1 || arrow.ParameterList.Rest == nil {
					t.Fatalf("async rest arrow parameters = %#v", arrow.ParameterList)
				}
				body, ok := arrow.Body.(*ast.ExpressionBody)
				if !ok { t.Fatalf("async rest arrow body = %T", arrow.Body) }
				if _, ok := body.Expression.(*ast.AwaitExpression); !ok { t.Fatalf("async rest arrow body expression = %T", body.Expression) }
			},
		},
		{
			source: `export default async (value);`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default { t.Fatalf("default async call export = %#v", statement) }
				expression, ok := node.Declaration.(*ast.ExpressionStatement)
				if !ok { t.Fatalf("async call declaration = %T", node.Declaration) }
				call, ok := expression.Expression.(*ast.CallExpression)
				if !ok { t.Fatalf("async call expression = %T", expression.Expression) }
				callee, ok := call.Callee.(*ast.Identifier)
				if !ok || string(callee.Name) != "async" { t.Fatalf("async call callee = %#v", call.Callee) }
			},
		},
		{
			source: `export default async (value = fallback, ...rest) => await value;`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default {
					t.Fatalf("default export = %#v", statement)
				}
				expression, ok := node.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("default async arrow declaration = %T", node.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || !arrow.Async {
					t.Fatalf("default async arrow expression = %#v", expression.Expression)
				}
				if arrow.ParameterList == nil || len(arrow.ParameterList.List) != 1 || arrow.ParameterList.Rest == nil {
					t.Fatalf("default async arrow parameters = %#v", arrow.ParameterList)
				}
				parameter := arrow.ParameterList.List[0]
				if parameter == nil || parameter.Initializer == nil {
					t.Fatalf("default parameter initializer = %#v", parameter)
				}
				fallback, ok := parameter.Initializer.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("default parameter initializer expression = %#v", parameter.Initializer)
				}
				if _, ok := parameter.Target.(*ast.Identifier); !ok {
					t.Fatalf("default parameter target = %T", parameter.Target)
				}
				rest, ok := arrow.ParameterList.Rest.(*ast.Identifier)
				if !ok || string(rest.Name) != "rest" {
					t.Fatalf("rest parameter = %#v", arrow.ParameterList.Rest)
				}
				body, ok := arrow.Body.(*ast.ExpressionBody)
				if !ok {
					t.Fatalf("default async arrow body = %T", arrow.Body)
				}
				if _, ok := body.Expression.(*ast.AwaitExpression); !ok {
					t.Fatalf("default async arrow body expression = %T", body.Expression)
				}
			},
		},
		{
			source: `export default function collect({first, ...remaining}) {}`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default export = %#v", statement)
				}
				declaration, ok := exportNode.Declaration.(*ast.FunctionDeclaration)
				if !ok {
					t.Fatalf("default function declaration = %T", exportNode.Declaration)
				}
				if len(declaration.Function.ParameterList.List) != 1 {
					t.Fatalf("ordinary parameters = %d, want 1", len(declaration.Function.ParameterList.List))
				}
				pattern, ok := declaration.Function.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok {
					t.Fatalf("function object binding pattern = %T", declaration.Function.ParameterList.List[0].Target)
				}
				if len(pattern.Properties) != 1 {
					t.Fatalf("function object pattern properties = %d, want 1", len(pattern.Properties))
				}
				first, ok := pattern.Properties[0].(*ast.PropertyShort)
				if !ok || string(first.Name.Name) != "first" {
					t.Fatalf("function first object-pattern property = %#v", pattern.Properties[0])
				}
				remaining, ok := pattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("function object-pattern rest binding = %#v", pattern.Rest)
				}
			},
		},
		{
			source: `export default ({café: value}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default Unicode-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("Unicode-key arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("Unicode-key arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 {
					t.Fatalf("Unicode-key object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok {
					t.Fatalf("Unicode-key property = %T", pattern.Properties[0])
				}
				key, ok := property.Key.(*ast.StringLiteral)
				if !ok || key.Value.String() != "café" {
					t.Fatalf("Unicode property key = %#v", property.Key)
				}
				value, ok := property.Value.(*ast.Identifier)
				if !ok || string(value.Name) != "value" {
					t.Fatalf("Unicode property binding = %#v", property.Value)
				}
			},
			},
		{
			source: `export default ({[key]: {value, ...remaining}}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default computed-property nested-object export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("computed-property nested-object arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("computed-property nested-object arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("outer object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed outer property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.Identifier)
				if !ok || string(key.Name) != "key" {
					t.Fatalf("computed outer key = %#v", property.Key)
				}
				nested, ok := property.Value.(*ast.ObjectPattern)
				if !ok || len(nested.Properties) != 1 {
					t.Fatalf("computed property nested object binding = %#v", property.Value)
				}
				value, ok := nested.Properties[0].(*ast.PropertyShort)
				if !ok || string(value.Name.Name) != "value" {
					t.Fatalf("nested shorthand binding = %#v", nested.Properties[0])
				}
				remaining, ok := nested.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("nested object rest binding = %#v", nested.Rest)
				}
			},
		},
		{
			source: `export default ({[key]: [value]}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default computed-property array-value export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("computed-property array-value arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("computed-property array-value arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.Identifier)
				if !ok || string(key.Name) != "key" {
					t.Fatalf("computed property key = %#v", property.Key)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("computed property array binding = %#v", property.Value)
				}
				value, ok := arrayPattern.Elements[0].(*ast.Identifier)
				if !ok || string(value.Name) != "value" {
					t.Fatalf("computed property array element = %#v", arrayPattern.Elements[0])
				}
			},
		},
		{
			source: `export default ([{[key]: value = fallback}]) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default array-nested-computed-default export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("array-nested-computed-default arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("array-nested-computed-default arrow = %#v", expression.Expression)
				}
				arrayPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("array binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				objectPattern, ok := arrayPattern.Elements[0].(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("nested object binding pattern = %#v", arrayPattern.Elements[0])
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("nested computed property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.Identifier)
				if !ok || string(key.Name) != "key" {
					t.Fatalf("nested computed key = %#v", property.Key)
				}
				initializer, ok := property.Value.(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("nested computed default initializer = %#v", property.Value)
				}
				binding, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(binding.Name) != "value" {
					t.Fatalf("nested computed default binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("nested computed default fallback = %#v", initializer.Right)
				}
			},
		},
		{
			source: `export default ({[--key]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default prefix-decrement key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("prefix-decrement key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("prefix-decrement key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("prefix-decrement key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed prefix-decrement key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.UnaryExpression)
				if !ok || key.Operator != token.DECREMENT || key.Postfix {
					t.Fatalf("computed prefix-decrement expression = %#v", property.Key)
				}
				operand, ok := key.Operand.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed prefix-decrement operand = %#v", key.Operand)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("prefix-decrement key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("prefix-decrement key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("prefix-decrement key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("prefix-decrement key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("prefix-decrement key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key = fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.ASSIGN {
					t.Fatalf("computed assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key &= fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default bitwise-and-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("bitwise-and-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("bitwise-and-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("bitwise-and-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed bitwise-and-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.AND {
					t.Fatalf("computed bitwise-and-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed bitwise-and-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed bitwise-and-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("bitwise-and-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("bitwise-and-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("bitwise-and-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("bitwise-and-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("bitwise-and-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key |= fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default bitwise-or-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("bitwise-or-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("bitwise-or-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("bitwise-or-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed bitwise-or-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.OR {
					t.Fatalf("computed bitwise-or-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed bitwise-or-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed bitwise-or-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("bitwise-or-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("bitwise-or-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("bitwise-or-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("bitwise-or-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("bitwise-or-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key ^= fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default bitwise-xor-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("bitwise-xor-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("bitwise-xor-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("bitwise-xor-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed bitwise-xor-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.EXCLUSIVE_OR {
					t.Fatalf("computed bitwise-xor-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed bitwise-xor-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed bitwise-xor-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("bitwise-xor-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("bitwise-xor-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("bitwise-xor-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("bitwise-xor-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("bitwise-xor-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key <<= fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default shift-left-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("shift-left-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("shift-left-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("shift-left-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed shift-left-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.SHIFT_LEFT {
					t.Fatalf("computed shift-left-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed shift-left-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed shift-left-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("shift-left-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("shift-left-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("shift-left-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("shift-left-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("shift-left-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key >>= fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default shift-right-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("shift-right-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("shift-right-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("shift-right-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed shift-right-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.SHIFT_RIGHT {
					t.Fatalf("computed shift-right-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed shift-right-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed shift-right-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("shift-right-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("shift-right-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("shift-right-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("shift-right-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("shift-right-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key >>>= fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default unsigned-shift-right-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("unsigned-shift-right-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("unsigned-shift-right-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("unsigned-shift-right-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed unsigned-shift-right-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.UNSIGNED_SHIFT_RIGHT {
					t.Fatalf("computed unsigned-shift-right-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed unsigned-shift-right-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed unsigned-shift-right-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("unsigned-shift-right-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("unsigned-shift-right-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("unsigned-shift-right-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("unsigned-shift-right-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("unsigned-shift-right-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key &&= fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default logical-and-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("logical-and-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("logical-and-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("logical-and-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed logical-and-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.LOGICAL_AND {
					t.Fatalf("computed logical-and-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed logical-and-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed logical-and-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("logical-and-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("logical-and-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("logical-and-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("logical-and-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("logical-and-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key ||= fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default logical-or-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("logical-or-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("logical-or-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("logical-or-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed logical-or-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.LOGICAL_OR {
					t.Fatalf("computed logical-or-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed logical-or-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed logical-or-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("logical-or-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("logical-or-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("logical-or-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("logical-or-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("logical-or-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key ??= fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default coalesce-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("coalesce-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("coalesce-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("coalesce-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed coalesce-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.COALESCE {
					t.Fatalf("computed coalesce-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed coalesce-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed coalesce-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("coalesce-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("coalesce-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("coalesce-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("coalesce-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("coalesce-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(key += fallback)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default compound-assignment-key key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("compound-assignment-key key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("compound-assignment-key key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("compound-assignment-key key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed compound-assignment-key key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.AssignExpression)
				if !ok || key.Operator != token.PLUS {
					t.Fatalf("computed compound-assignment-key expression = %#v", property.Key)
				}
				operand, ok := key.Left.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed compound-assignment-key left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "fallback" {
					t.Fatalf("computed compound-assignment-key right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("compound-assignment-key key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("compound-assignment-key key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("compound-assignment-key key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("compound-assignment-key key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("compound-assignment-key key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[key--]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default postfix-decrement key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("postfix-decrement key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("postfix-decrement key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("postfix-decrement key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed postfix-decrement key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.UnaryExpression)
				if !ok || key.Operator != token.DECREMENT || !key.Postfix {
					t.Fatalf("computed postfix-decrement expression = %#v", property.Key)
				}
				operand, ok := key.Operand.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed postfix-decrement operand = %#v", key.Operand)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("postfix-decrement key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("postfix-decrement key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("postfix-decrement key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("postfix-decrement key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("postfix-decrement key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[key++]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default postfix-update key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("postfix-update key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("postfix-update key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("postfix-update key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed postfix-update key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.UnaryExpression)
				if !ok || key.Operator != token.INCREMENT || !key.Postfix {
					t.Fatalf("computed postfix-update expression = %#v", property.Key)
				}
				operand, ok := key.Operand.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed postfix-update operand = %#v", key.Operand)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("postfix-update key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("postfix-update key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("postfix-update key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("postfix-update key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("postfix-update key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[++key]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default update-key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("update-key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("update-key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("update-key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed update-key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.UnaryExpression)
				if !ok || key.Operator != token.INCREMENT || key.Postfix {
					t.Fatalf("computed prefix-update key = %#v", property.Key)
				}
				operand, ok := key.Operand.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed prefix-update operand = %#v", key.Operand)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("update-key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("update-key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("update-key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("update-key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("update-key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[-key]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default unary-key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("unary-key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("unary-key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("unary-key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed unary-key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.UnaryExpression)
				if !ok || key.Operator != token.MINUS || key.Postfix {
					t.Fatalf("computed unary key = %#v", property.Key)
				}
				operand, ok := key.Operand.(*ast.Identifier)
				if !ok || string(operand.Name) != "key" {
					t.Fatalf("computed unary key operand = %#v", key.Operand)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("unary-key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("unary-key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("unary-key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("unary-key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("unary-key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[(primary, secondary)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default sequence-key array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("sequence-key array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("sequence-key array binding arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("sequence-key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed sequence-key property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.SequenceExpression)
				if !ok || len(key.Sequence) != 2 {
					t.Fatalf("computed sequence key = %#v", property.Key)
				}
				primary, ok := key.Sequence[0].(*ast.Identifier)
				if !ok || string(primary.Name) != "primary" {
					t.Fatalf("computed sequence first expression = %#v", key.Sequence[0])
				}
				secondary, ok := key.Sequence[1].(*ast.Identifier)
				if !ok || string(secondary.Name) != "secondary" {
					t.Fatalf("computed sequence second expression = %#v", key.Sequence[1])
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("sequence-key array binding pattern = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("sequence-key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("sequence-key array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("sequence-key array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("sequence-key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[outer]: {[inner]: [first = fallback, ...remaining]}}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default nested-computed array binding export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("nested-computed array binding declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("nested-computed array binding arrow = %#v", expression.Expression)
				}
				outerPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(outerPattern.Properties) != 1 {
					t.Fatalf("outer computed object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				outerProperty, ok := outerPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !outerProperty.Computed {
					t.Fatalf("outer computed property = %#v", outerPattern.Properties[0])
				}
				outerKey, ok := outerProperty.Key.(*ast.Identifier)
				if !ok || string(outerKey.Name) != "outer" {
					t.Fatalf("outer computed key = %#v", outerProperty.Key)
				}
				innerPattern, ok := outerProperty.Value.(*ast.ObjectPattern)
				if !ok || len(innerPattern.Properties) != 1 {
					t.Fatalf("inner object binding pattern = %#v", outerProperty.Value)
				}
				innerProperty, ok := innerPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !innerProperty.Computed {
					t.Fatalf("inner computed property = %#v", innerPattern.Properties[0])
				}
				innerKey, ok := innerProperty.Key.(*ast.Identifier)
				if !ok || string(innerKey.Name) != "inner" {
					t.Fatalf("inner computed key = %#v", innerProperty.Key)
				}
				arrayPattern, ok := innerProperty.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("nested computed array binding pattern = %#v", innerProperty.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("nested computed array default = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("nested computed array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("nested computed array fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("nested computed array rest = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[condition ? left : right]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default conditional-key array-default-rest export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("conditional-key array-default-rest declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("conditional-key array-default-rest arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("conditional-key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed conditional-key array property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.ConditionalExpression)
				if !ok {
					t.Fatalf("computed conditional array key = %#v", property.Key)
				}
				condition, ok := key.Test.(*ast.Identifier)
				if !ok || string(condition.Name) != "condition" {
					t.Fatalf("computed conditional array test = %#v", key.Test)
				}
				left, ok := key.Consequent.(*ast.Identifier)
				if !ok || string(left.Name) != "left" {
					t.Fatalf("computed conditional array consequent = %#v", key.Consequent)
				}
				right, ok := key.Alternate.(*ast.Identifier)
				if !ok || string(right.Name) != "right" {
					t.Fatalf("computed conditional array alternate = %#v", key.Alternate)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("conditional-key computed property array = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("conditional-key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("conditional-key array default binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("conditional-key array default fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("conditional-key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[key + suffix]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default binary-key array-default-rest export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("binary-key array-default-rest declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("binary-key array-default-rest arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("binary-key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed binary-key array property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.BinaryExpression)
				if !ok || key.Operator != token.PLUS {
					t.Fatalf("computed binary array key = %#v", property.Key)
				}
				left, ok := key.Left.(*ast.Identifier)
				if !ok || string(left.Name) != "key" {
					t.Fatalf("computed binary array left operand = %#v", key.Left)
				}
				right, ok := key.Right.(*ast.Identifier)
				if !ok || string(right.Name) != "suffix" {
					t.Fatalf("computed binary array right operand = %#v", key.Right)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("binary-key computed property array = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("binary-key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("binary-key array default binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("binary-key array default fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("binary-key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[resolve(key)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default call-key array-default-rest export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("call-key array-default-rest declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("call-key array-default-rest arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("call-key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed call-key array property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.CallExpression)
				if !ok || len(key.ArgumentList) != 1 {
					t.Fatalf("computed call array key = %#v", property.Key)
				}
				callee, ok := key.Callee.(*ast.Identifier)
				if !ok || string(callee.Name) != "resolve" {
					t.Fatalf("computed call array callee = %#v", key.Callee)
				}
				argument, ok := key.ArgumentList[0].(*ast.Identifier)
				if !ok || string(argument.Name) != "key" {
					t.Fatalf("computed call array argument = %#v", key.ArgumentList[0])
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("call-key computed property array = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("call-key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("call-key array default binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("call-key array default fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("call-key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[source.field]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default member-key array-default-rest export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("member-key array-default-rest declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("member-key array-default-rest arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("member-key object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed member array property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.DotExpression)
				if !ok || string(key.Identifier.Name) != "field" {
					t.Fatalf("computed member array key = %#v", property.Key)
				}
				receiver, ok := key.Left.(*ast.Identifier)
				if !ok || string(receiver.Name) != "source" {
					t.Fatalf("computed member array receiver = %#v", key.Left)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("member-key computed property array = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("member-key array default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("member-key array default binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("member-key array default fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("member-key array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[key]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default computed-property array-default-rest export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("computed-property array-default-rest arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("computed-property array-default-rest arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("outer object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed array property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.Identifier)
				if !ok || string(key.Name) != "key" {
					t.Fatalf("computed array key = %#v", property.Key)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("computed property array binding = %#v", property.Value)
				}
				initializer, ok := arrayPattern.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("array element default initializer = %#v", arrayPattern.Elements[0])
				}
				first, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("array default binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("array default fallback = %#v", initializer.Right)
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("computed property array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({[key]: [first, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default computed-property array-rest export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("computed-property array-rest arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("computed-property array-rest arrow = %#v", expression.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("outer object binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed array property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.Identifier)
				if !ok || string(key.Name) != "key" {
					t.Fatalf("computed array key = %#v", property.Key)
				}
				arrayPattern, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("computed property array binding = %#v", property.Value)
				}
				first, ok := arrayPattern.Elements[0].(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("computed property first binding = %#v", arrayPattern.Elements[0])
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("computed property array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ([{[key]: value}]) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default array-nested-computed-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("array-nested-computed-key arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("array-nested-computed-key arrow = %#v", expression.Expression)
				}
				arrayPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ArrayPattern)
				if !ok || len(arrayPattern.Elements) != 1 {
					t.Fatalf("array binding pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				objectPattern, ok := arrayPattern.Elements[0].(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("nested object binding pattern = %#v", arrayPattern.Elements[0])
				}
				property, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("nested computed property = %#v", objectPattern.Properties[0])
				}
				key, ok := property.Key.(*ast.Identifier)
				if !ok || string(key.Name) != "key" {
					t.Fatalf("nested computed key = %#v", property.Key)
				}
				value, ok := property.Value.(*ast.Identifier)
				if !ok || string(value.Name) != "value" {
					t.Fatalf("nested computed binding = %#v", property.Value)
				}
			},
		},
		{
			source: `export default ({outer: {[key]: value = fallback}}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default nested-computed-default export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("nested-computed-default arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("nested-computed-default arrow = %#v", expression.Expression)
				}
				outerPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(outerPattern.Properties) != 1 {
					t.Fatalf("outer object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				outerProperty, ok := outerPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || outerProperty.Computed {
					t.Fatalf("outer keyed property = %#v", outerPattern.Properties[0])
				}
				nestedPattern, ok := outerProperty.Value.(*ast.ObjectPattern)
				if !ok || len(nestedPattern.Properties) != 1 {
					t.Fatalf("nested object pattern = %#v", outerProperty.Value)
				}
				nestedProperty, ok := nestedPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !nestedProperty.Computed {
					t.Fatalf("nested computed property = %#v", nestedPattern.Properties[0])
				}
				key, ok := nestedProperty.Key.(*ast.Identifier)
				if !ok || string(key.Name) != "key" {
					t.Fatalf("nested computed key = %#v", nestedProperty.Key)
				}
				initializer, ok := nestedProperty.Value.(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("nested computed default initializer = %#v", nestedProperty.Value)
				}
				binding, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(binding.Name) != "value" {
					t.Fatalf("nested computed default binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("nested computed default fallback = %#v", initializer.Right)
				}
			},
		},
		{
			source: `export default ({outer: {[key]: value}}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default nested-computed-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("nested-computed-key arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("nested-computed-key arrow = %#v", expression.Expression)
				}
				outerPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(outerPattern.Properties) != 1 {
					t.Fatalf("outer object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				outerProperty, ok := outerPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || outerProperty.Computed {
					t.Fatalf("outer keyed property = %#v", outerPattern.Properties[0])
				}
				outerKey, ok := outerProperty.Key.(*ast.StringLiteral)
				if !ok || outerKey.Value.String() != "outer" {
					t.Fatalf("outer property key = %#v", outerProperty.Key)
				}
				nestedPattern, ok := outerProperty.Value.(*ast.ObjectPattern)
				if !ok || len(nestedPattern.Properties) != 1 {
					t.Fatalf("nested object pattern = %#v", outerProperty.Value)
				}
				nestedProperty, ok := nestedPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !nestedProperty.Computed {
					t.Fatalf("nested computed property = %#v", nestedPattern.Properties[0])
				}
				nestedKey, ok := nestedProperty.Key.(*ast.Identifier)
				if !ok || string(nestedKey.Name) != "key" {
					t.Fatalf("nested computed key = %#v", nestedProperty.Key)
				}
				value, ok := nestedProperty.Value.(*ast.Identifier)
				if !ok || string(value.Name) != "value" {
					t.Fatalf("nested computed binding = %#v", nestedProperty.Value)
				}
			},
		},
		{
			source: `export default ({[resolve(key)]: value}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default call-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("call-key arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("call-key arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 {
					t.Fatalf("call-key object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed call property = %#v", pattern.Properties[0])
				}
				key, ok := property.Key.(*ast.CallExpression)
				if !ok || len(key.ArgumentList) != 1 {
					t.Fatalf("computed call key = %#v", property.Key)
				}
				callee, ok := key.Callee.(*ast.Identifier)
				if !ok || string(callee.Name) != "resolve" {
					t.Fatalf("computed call callee = %#v", key.Callee)
				}
				argument, ok := key.ArgumentList[0].(*ast.Identifier)
				if !ok || string(argument.Name) != "key" {
					t.Fatalf("computed call argument = %#v", key.ArgumentList[0])
				}
				value, ok := property.Value.(*ast.Identifier)
				if !ok || string(value.Name) != "value" {
					t.Fatalf("computed call property binding = %#v", property.Value)
				}
			},
		},
		{
			source: `export default ({[source.field]: value}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default member-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("member-key arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("member-key arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 {
					t.Fatalf("member-key object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed member property = %#v", pattern.Properties[0])
				}
				key, ok := property.Key.(*ast.DotExpression)
				if !ok || string(key.Identifier.Name) != "field" {
					t.Fatalf("computed member key = %#v", property.Key)
				}
				left, ok := key.Left.(*ast.Identifier)
				if !ok || string(left.Name) != "source" {
					t.Fatalf("computed member receiver = %#v", key.Left)
				}
				value, ok := property.Value.(*ast.Identifier)
				if !ok || string(value.Name) != "value" {
					t.Fatalf("computed member property binding = %#v", property.Value)
				}
			},
		},
		{
			source: `export default ({["field"]: value}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default computed-string-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("computed-string-key arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("computed-string-key arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 {
					t.Fatalf("computed-string-key object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed string property = %#v", pattern.Properties[0])
				}
				key, ok := property.Key.(*ast.StringLiteral)
				if !ok || key.Value.String() != "field" {
					t.Fatalf("computed string property key = %#v", property.Key)
				}
				value, ok := property.Value.(*ast.Identifier)
				if !ok || string(value.Name) != "value" {
					t.Fatalf("computed string property binding = %#v", property.Value)
				}
			},
		},
		{
			source: `export default ({[key]: value}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default computed-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("computed-key arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("computed-key arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 {
					t.Fatalf("computed-key object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("computed property = %#v", pattern.Properties[0])
				}
				key, ok := property.Key.(*ast.Identifier)
				if !ok || string(key.Name) != "key" {
					t.Fatalf("computed property key = %#v", property.Key)
				}
				value, ok := property.Value.(*ast.Identifier)
				if !ok || string(value.Name) != "value" {
					t.Fatalf("computed property binding = %#v", property.Value)
				}
			},
		},
		{
			source: `export default ({items: [first, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default export = %#v", statement)
				}
				expressionStatement, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("nested array-pattern declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expressionStatement.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("nested array-pattern arrow = %#v", expressionStatement.Expression)
				}
				objectPattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(objectPattern.Properties) != 1 {
					t.Fatalf("outer object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				items, ok := objectPattern.Properties[0].(*ast.PropertyKeyed)
				if !ok {
					t.Fatalf("items property = %T", objectPattern.Properties[0])
				}
				itemsKey, keyOK := items.Key.(*ast.StringLiteral)
				arrayPattern, valueOK := items.Value.(*ast.ArrayPattern)
				if !keyOK || itemsKey.Value.String() != "items" || !valueOK {
					t.Fatalf("items property key/value = %#v / %#v", items.Key, items.Value)
				}
				if len(arrayPattern.Elements) != 1 {
					t.Fatalf("nested array elements = %d, want 1", len(arrayPattern.Elements))
				}
				first, ok := arrayPattern.Elements[0].(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("nested array first binding = %#v", arrayPattern.Elements[0])
				}
				remaining, ok := arrayPattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("nested array rest binding = %#v", arrayPattern.Rest)
				}
			},
		},
		{
			source: `export default ({source: local, nested: {value}}) => local;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default export = %#v", statement)
				}
				expressionStatement, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("aliased nested object-pattern declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expressionStatement.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("aliased nested object-pattern arrow = %#v", expressionStatement.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 2 {
					t.Fatalf("outer object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				alias, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok {
					t.Fatalf("aliased property = %T", pattern.Properties[0])
				}
				aliasKey, keyOK := alias.Key.(*ast.StringLiteral)
				aliasValue, valueOK := alias.Value.(*ast.Identifier)
				if !keyOK || aliasKey.Value.String() != "source" || !valueOK || string(aliasValue.Name) != "local" {
					t.Fatalf("aliased property key/value = %#v / %#v", alias.Key, alias.Value)
				}
				nestedProperty, ok := pattern.Properties[1].(*ast.PropertyKeyed)
				if !ok {
					t.Fatalf("nested property = %T", pattern.Properties[1])
				}
				nestedKey, keyOK := nestedProperty.Key.(*ast.StringLiteral)
				nestedPattern, valueOK := nestedProperty.Value.(*ast.ObjectPattern)
				if !keyOK || nestedKey.Value.String() != "nested" || !valueOK {
					t.Fatalf("nested property key/value = %#v / %#v", nestedProperty.Key, nestedProperty.Value)
				}
				if len(nestedPattern.Properties) != 1 {
					t.Fatalf("nested object properties = %d, want 1", len(nestedPattern.Properties))
				}
				value, ok := nestedPattern.Properties[0].(*ast.PropertyShort)
				if !ok || string(value.Name.Name) != "value" {
					t.Fatalf("nested shorthand property = %#v", nestedPattern.Properties[0])
				}
			},
		},
		{
			source: `export default ({first} = fallback) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default export = %#v", statement)
				}
				expressionStatement, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("default initialized object-pattern declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expressionStatement.Expression.(*ast.ArrowFunctionLiteral)
				if !ok {
					t.Fatalf("default initialized object-pattern expression = %T", expressionStatement.Expression)
				}
				if len(arrow.ParameterList.List) != 1 {
					t.Fatalf("ordinary parameters = %d, want 1", len(arrow.ParameterList.List))
				}
				parameter := arrow.ParameterList.List[0]
				pattern, ok := parameter.Target.(*ast.ObjectPattern)
				if !ok {
					t.Fatalf("initialized object binding pattern = %T", parameter.Target)
				}
				if len(pattern.Properties) != 1 {
					t.Fatalf("initialized object pattern properties = %d, want 1", len(pattern.Properties))
				}
				first, ok := pattern.Properties[0].(*ast.PropertyShort)
				if !ok || string(first.Name.Name) != "first" {
					t.Fatalf("initialized object-pattern property = %#v", pattern.Properties[0])
				}
				fallback, ok := parameter.Initializer.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("object-pattern parameter initializer = %#v", parameter.Initializer)
				}
			},
		},
		{
			source: `export default ({first, ...remaining}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default export = %#v", statement)
				}
				expressionStatement, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("default object-pattern arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expressionStatement.Expression.(*ast.ArrowFunctionLiteral)
				if !ok {
					t.Fatalf("default object-pattern arrow expression = %T", expressionStatement.Expression)
				}
				if len(arrow.ParameterList.List) != 1 {
					t.Fatalf("ordinary parameters = %d, want 1", len(arrow.ParameterList.List))
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok {
					t.Fatalf("object binding pattern = %T", arrow.ParameterList.List[0].Target)
				}
				if len(pattern.Properties) != 1 {
					t.Fatalf("object pattern properties = %d, want 1", len(pattern.Properties))
				}
				first, ok := pattern.Properties[0].(*ast.PropertyShort)
				if !ok || string(first.Name.Name) != "first" {
					t.Fatalf("first object-pattern property = %#v", pattern.Properties[0])
				}
				remaining, ok := pattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("object-pattern rest binding = %#v", pattern.Rest)
				}
			},
		},
		{
			source: `export default (...[first, ...remaining]) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default export = %#v", statement)
				}
				expressionStatement, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("default rest arrow declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expressionStatement.Expression.(*ast.ArrowFunctionLiteral)
				if !ok {
					t.Fatalf("default rest arrow expression = %T", expressionStatement.Expression)
				}
				if len(arrow.ParameterList.List) != 0 {
					t.Fatalf("ordinary parameters = %d, want 0", len(arrow.ParameterList.List))
				}
				pattern, ok := arrow.ParameterList.Rest.(*ast.ArrayPattern)
				if !ok {
					t.Fatalf("rest binding pattern = %T", arrow.ParameterList.Rest)
				}
				if len(pattern.Elements) != 1 {
					t.Fatalf("rest array elements = %d, want 1", len(pattern.Elements))
				}
				first, ok := pattern.Elements[0].(*ast.Identifier)
				if !ok || string(first.Name) != "first" {
					t.Fatalf("first rest-pattern binding = %#v", pattern.Elements[0])
				}
				remaining, ok := pattern.Rest.(*ast.Identifier)
				if !ok || string(remaining.Name) != "remaining" {
					t.Fatalf("nested rest-pattern binding = %#v", pattern.Rest)
				}
			},
		},
		{
			source: `export default 42;`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default || node.Declaration == nil { t.Fatalf("default export = %#v", statement) }
			},
		},
		{
			source: `export default ({[(subtract -= fallback)]: [first = fallback, ...remaining], [(multiply *= fallback)]: [second = fallback, ...rest], [(exponent **= fallback)]: [third = fallback, ...others], [(divide /= fallback)]: [fourth = fallback, ...tail], [(remainder %= fallback)]: [fifth = fallback, ...last]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default arithmetic-assignment computed-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("arithmetic-assignment computed-key declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || arrow.ParameterList == nil || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("arithmetic-assignment computed-key arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 5 {
					t.Fatalf("arithmetic-assignment object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				cases := []struct {
					operator token.Token
					key      string
					binding  string
					rest     string
				}{
					{token.MINUS, "subtract", "first", "remaining"},
					{token.MULTIPLY, "multiply", "second", "rest"},
					{token.EXPONENT, "exponent", "third", "others"},
					{token.SLASH, "divide", "fourth", "tail"},
					{token.REMAINDER, "remainder", "fifth", "last"},
				}
				for i, want := range cases {
					property, ok := pattern.Properties[i].(*ast.PropertyKeyed)
					if !ok || !property.Computed {
						t.Fatalf("arithmetic-assignment property %d = %#v", i, pattern.Properties[i])
					}
					assignment, ok := property.Key.(*ast.AssignExpression)
					if !ok || assignment.Operator != want.operator {
						t.Fatalf("arithmetic-assignment computed key %d = %#v, want operator %s", i, property.Key, want.operator)
					}
					key, ok := assignment.Left.(*ast.Identifier)
					if !ok || string(key.Name) != want.key {
						t.Fatalf("arithmetic-assignment key operand %d = %#v", i, assignment.Left)
					}
					fallback, ok := assignment.Right.(*ast.Identifier)
					if !ok || string(fallback.Name) != "fallback" {
						t.Fatalf("arithmetic-assignment fallback %d = %#v", i, assignment.Right)
					}
					array, ok := property.Value.(*ast.ArrayPattern)
					if !ok || len(array.Elements) != 1 {
						t.Fatalf("arithmetic-assignment array pattern %d = %#v", i, property.Value)
					}
					initializer, ok := array.Elements[0].(*ast.AssignExpression)
					if !ok || initializer.Operator != token.ASSIGN {
						t.Fatalf("arithmetic-assignment array default %d = %#v", i, array.Elements[0])
					}
					binding, ok := initializer.Left.(*ast.Identifier)
					if !ok || string(binding.Name) != want.binding {
						t.Fatalf("arithmetic-assignment array binding %d = %#v", i, initializer.Left)
					}
					defaultValue, ok := initializer.Right.(*ast.Identifier)
					if !ok || string(defaultValue.Name) != "fallback" {
						t.Fatalf("arithmetic-assignment array fallback %d = %#v", i, initializer.Right)
					}
					rest, ok := array.Rest.(*ast.Identifier)
					if !ok || string(rest.Name) != want.rest {
						t.Fatalf("arithmetic-assignment array rest %d = %#v", i, array.Rest)
					}
				}
			},
		},
		{
			source: `export default ({[+positive]: [first = fallback, ...positiveRest], [!negated]: [second = fallback, ...notRest], [~inverted]: [third = fallback, ...bitwiseRest], [delete removable]: [fourth = fallback, ...deleteRest], [void ignored]: [fifth = fallback, ...voidRest], [typeof typed]: [sixth = fallback, ...typeofRest]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default unary computed-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("unary computed-key declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || arrow.ParameterList == nil || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("unary computed-key arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 6 {
					t.Fatalf("unary computed-key object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				cases := []struct {
					operator token.Token
					operand  string
					binding  string
					rest     string
				}{
					{token.PLUS, "positive", "first", "positiveRest"},
					{token.NOT, "negated", "second", "notRest"},
					{token.BITWISE_NOT, "inverted", "third", "bitwiseRest"},
					{token.DELETE, "removable", "fourth", "deleteRest"},
					{token.VOID, "ignored", "fifth", "voidRest"},
					{token.TYPEOF, "typed", "sixth", "typeofRest"},
				}
				for i, want := range cases {
					property, ok := pattern.Properties[i].(*ast.PropertyKeyed)
					if !ok || !property.Computed {
						t.Fatalf("unary computed property %d = %#v", i, pattern.Properties[i])
					}
					unary, ok := property.Key.(*ast.UnaryExpression)
					if !ok || unary.Operator != want.operator {
						t.Fatalf("unary computed key %d = %#v, want operator %s", i, property.Key, want.operator)
					}
					operand, ok := unary.Operand.(*ast.Identifier)
					if !ok || string(operand.Name) != want.operand {
						t.Fatalf("unary computed key operand %d = %#v", i, unary.Operand)
					}
					array, ok := property.Value.(*ast.ArrayPattern)
					if !ok || len(array.Elements) != 1 {
						t.Fatalf("unary computed array pattern %d = %#v", i, property.Value)
					}
					initializer, ok := array.Elements[0].(*ast.AssignExpression)
					if !ok || initializer.Operator != token.ASSIGN {
						t.Fatalf("unary computed array default %d = %#v", i, array.Elements[0])
					}
					binding, ok := initializer.Left.(*ast.Identifier)
					if !ok || string(binding.Name) != want.binding {
						t.Fatalf("unary computed array binding %d = %#v", i, initializer.Left)
					}
					defaultValue, ok := initializer.Right.(*ast.Identifier)
					if !ok || string(defaultValue.Name) != "fallback" {
						t.Fatalf("unary computed array fallback %d = %#v", i, initializer.Right)
					}
					rest, ok := array.Rest.(*ast.Identifier)
					if !ok || string(rest.Name) != want.rest {
						t.Fatalf("unary computed array rest %d = %#v", i, array.Rest)
					}
				}
			},
		},
		{
			source: `export default ({[source?.field]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default optional-chain computed-key export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("optional-chain computed-key declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || arrow.ParameterList == nil || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("optional-chain computed-key arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 {
					t.Fatalf("optional-chain computed-key object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("optional-chain computed property = %#v", pattern.Properties[0])
				}
				chain, ok := property.Key.(*ast.OptionalChain)
				if !ok {
					t.Fatalf("computed optional chain = %#v", property.Key)
				}
				member, ok := chain.Expression.(*ast.DotExpression)
				if !ok || string(member.Identifier.Name) != "field" {
					t.Fatalf("optional-chain member = %#v", chain.Expression)
				}
				optional, ok := member.Left.(*ast.Optional)
				if !ok {
					t.Fatalf("optional-chain receiver segment = %#v", member.Left)
				}
				receiver, ok := optional.Expression.(*ast.Identifier)
				if !ok || string(receiver.Name) != "source" {
					t.Fatalf("optional-chain receiver = %#v", optional.Expression)
				}
				array, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(array.Elements) != 1 {
					t.Fatalf("optional-chain array pattern = %#v", property.Value)
				}
				initializer, ok := array.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("optional-chain array default = %#v", array.Elements[0])
				}
				binding, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(binding.Name) != "first" {
					t.Fatalf("optional-chain array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("optional-chain array fallback = %#v", initializer.Right)
				}
				rest, ok := array.Rest.(*ast.Identifier)
				if !ok || string(rest.Name) != "remaining" {
					t.Fatalf("optional-chain array rest = %#v", array.Rest)
				}
			},
		},
		{
			source: `export default ({[source?.[field]]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default optional-computed-member export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("optional-computed-member declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || arrow.ParameterList == nil || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("optional-computed-member arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 {
					t.Fatalf("optional-computed-member object pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				property, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed {
					t.Fatalf("optional-computed-member property = %#v", pattern.Properties[0])
				}
				chain, ok := property.Key.(*ast.OptionalChain)
				if !ok {
					t.Fatalf("optional-computed-member chain = %#v", property.Key)
				}
				member, ok := chain.Expression.(*ast.BracketExpression)
				if !ok {
					t.Fatalf("optional-computed-member segment = %#v", chain.Expression)
				}
				optional, ok := member.Left.(*ast.Optional)
				if !ok {
					t.Fatalf("optional-computed-member receiver segment = %#v", member.Left)
				}
				receiver, ok := optional.Expression.(*ast.Identifier)
				if !ok || string(receiver.Name) != "source" {
					t.Fatalf("optional-computed-member receiver = %#v", optional.Expression)
				}
				key, ok := member.Member.(*ast.Identifier)
				if !ok || string(key.Name) != "field" {
					t.Fatalf("optional-computed-member key = %#v", member.Member)
				}
				array, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(array.Elements) != 1 {
					t.Fatalf("optional-computed-member array pattern = %#v", property.Value)
				}
				initializer, ok := array.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("optional-computed-member array default = %#v", array.Elements[0])
				}
				binding, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(binding.Name) != "first" {
					t.Fatalf("optional-computed-member array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("optional-computed-member array fallback = %#v", initializer.Right)
				}
				rest, ok := array.Rest.(*ast.Identifier)
				if !ok || string(rest.Name) != "remaining" {
					t.Fatalf("optional-computed-member array rest = %#v", array.Rest)
				}
			},
		},
		{
			source: `export default ({[source?.field]: {nested: value = fallback, ...remaining}}) => value;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default optional-chain nested-object export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("optional-chain nested-object declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || arrow.ParameterList == nil || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("optional-chain nested-object arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 {
					t.Fatalf("optional-chain nested-object outer pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				outer, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !outer.Computed {
					t.Fatalf("optional-chain nested-object computed property = %#v", pattern.Properties[0])
				}
				inner, ok := outer.Value.(*ast.ObjectPattern)
				if !ok || len(inner.Properties) != 1 {
					t.Fatalf("optional-chain nested object pattern = %#v", outer.Value)
				}
				property, ok := inner.Properties[0].(*ast.PropertyKeyed)
				if !ok || property.Computed {
					t.Fatalf("nested object property = %#v", inner.Properties[0])
				}
				key, ok := property.Key.(*ast.StringLiteral)
				if !ok || key.Literal != "nested" {
					t.Fatalf("nested object key = %#v", property.Key)
				}
				initializer, ok := property.Value.(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("nested object default = %#v", property.Value)
				}
				binding, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(binding.Name) != "value" {
					t.Fatalf("nested object binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("nested object fallback = %#v", initializer.Right)
				}
				rest, ok := inner.Rest.(*ast.Identifier)
				if !ok || string(rest.Name) != "remaining" {
					t.Fatalf("nested object rest = %#v", inner.Rest)
				}
			},
		},
		{
			source: `export default ({[source?.field]: {nested: [first = fallback, ...remaining], ...rest}}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("default optional-chain nested-array export = %#v", statement)
				}
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok {
					t.Fatalf("optional-chain nested-array declaration = %T", exportNode.Declaration)
				}
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || arrow.ParameterList == nil || len(arrow.ParameterList.List) != 1 {
					t.Fatalf("optional-chain nested-array arrow = %#v", expression.Expression)
				}
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 {
					t.Fatalf("optional-chain nested-array outer pattern = %#v", arrow.ParameterList.List[0].Target)
				}
				outer, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !outer.Computed {
					t.Fatalf("optional-chain nested-array computed property = %#v", pattern.Properties[0])
				}
				inner, ok := outer.Value.(*ast.ObjectPattern)
				if !ok || len(inner.Properties) != 1 {
					t.Fatalf("optional-chain nested-array object pattern = %#v", outer.Value)
				}
				property, ok := inner.Properties[0].(*ast.PropertyKeyed)
				if !ok || property.Computed {
					t.Fatalf("nested array property = %#v", inner.Properties[0])
				}
				key, ok := property.Key.(*ast.StringLiteral)
				if !ok || key.Literal != "nested" {
					t.Fatalf("nested array key = %#v", property.Key)
				}
				array, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(array.Elements) != 1 {
					t.Fatalf("nested array pattern = %#v", property.Value)
				}
				initializer, ok := array.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN {
					t.Fatalf("nested array default = %#v", array.Elements[0])
				}
				binding, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(binding.Name) != "first" {
					t.Fatalf("nested array binding = %#v", initializer.Left)
				}
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" {
					t.Fatalf("nested array fallback = %#v", initializer.Right)
				}
				rest, ok := array.Rest.(*ast.Identifier)
				if !ok || string(rest.Name) != "remaining" {
					t.Fatalf("nested array rest = %#v", array.Rest)
				}
				objectRest, ok := inner.Rest.(*ast.Identifier)
				if !ok || string(objectRest.Name) != "rest" {
					t.Fatalf("nested object rest = %#v", inner.Rest)
				}
			},
		},
		{
			source: `export default ({[resolve?.(key)]: [first = fallback, ...remaining]}) => first;`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default { t.Fatalf("default optional-call computed-key export = %#v", statement) }
				expression, ok := exportNode.Declaration.(*ast.ExpressionStatement)
				if !ok { t.Fatalf("optional-call computed-key declaration = %T", exportNode.Declaration) }
				arrow, ok := expression.Expression.(*ast.ArrowFunctionLiteral)
				if !ok || arrow.ParameterList == nil || len(arrow.ParameterList.List) != 1 { t.Fatalf("optional-call computed-key arrow = %#v", expression.Expression) }
				pattern, ok := arrow.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 { t.Fatalf("optional-call object pattern = %#v", arrow.ParameterList.List[0].Target) }
				property, ok := pattern.Properties[0].(*ast.PropertyKeyed)
				if !ok || !property.Computed { t.Fatalf("optional-call computed property = %#v", pattern.Properties[0]) }
				chain, ok := property.Key.(*ast.OptionalChain)
				if !ok { t.Fatalf("optional-call chain = %#v", property.Key) }
				call, ok := chain.Expression.(*ast.CallExpression)
				if !ok || len(call.ArgumentList) != 1 { t.Fatalf("optional-chain call expression = %#v", chain.Expression) }
				optionalCallee, ok := call.Callee.(*ast.Optional)
				if !ok { t.Fatalf("optional call callee = %#v", call.Callee) }
				callee, ok := optionalCallee.Expression.(*ast.Identifier)
				if !ok || string(callee.Name) != "resolve" { t.Fatalf("optional call target = %#v", optionalCallee.Expression) }
				argument, ok := call.ArgumentList[0].(*ast.Identifier)
				if !ok || string(argument.Name) != "key" { t.Fatalf("optional call argument = %#v", call.ArgumentList[0]) }
				array, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(array.Elements) != 1 { t.Fatalf("optional-call array pattern = %#v", property.Value) }
				initializer, ok := array.Elements[0].(*ast.AssignExpression)
				if !ok || initializer.Operator != token.ASSIGN { t.Fatalf("optional-call array default = %#v", array.Elements[0]) }
				binding, ok := initializer.Left.(*ast.Identifier)
				if !ok || string(binding.Name) != "first" { t.Fatalf("optional-call array binding = %#v", initializer.Left) }
				fallback, ok := initializer.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" { t.Fatalf("optional-call array fallback = %#v", initializer.Right) }
				rest, ok := array.Rest.(*ast.Identifier)
				if !ok || string(rest.Name) != "remaining" { t.Fatalf("optional-call array rest = %#v", array.Rest) }
			},
		},
		{
			`export default ({[resolve?.(key)]: {nested: [first = fallback, ...remaining], ...rest}}) => first;`,
			func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default {
					t.Fatalf("optional-call nested-pattern export = %#v", statement)
				}
			},
		},

		{
			source: `export default async function load({value}, ...remaining) { await value; }`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default { t.Fatalf("default async function export = %#v", statement) }
				declaration, ok := exportNode.Declaration.(*ast.FunctionDeclaration)
				if !ok { t.Fatalf("default async function declaration = %T", exportNode.Declaration) }
				if declaration.Function == nil || !declaration.Function.Async { t.Fatalf("async function literal = %#v", declaration.Function) }
				if declaration.Function.ParameterList == nil || len(declaration.Function.ParameterList.List) != 1 || declaration.Function.ParameterList.Rest == nil {
					t.Fatalf("async function parameters = %#v", declaration.Function.ParameterList)
				}
				pattern, ok := declaration.Function.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(pattern.Properties) != 1 { t.Fatalf("async function object parameter = %#v", declaration.Function.ParameterList.List[0].Target) }
				property, ok := pattern.Properties[0].(*ast.PropertyShort)
				if !ok || string(property.Name.Name) != "value" { t.Fatalf("async function parameter property = %#v", pattern.Properties[0]) }
				rest, ok := declaration.Function.ParameterList.Rest.(*ast.Identifier)
				if !ok || string(rest.Name) != "remaining" { t.Fatalf("async function rest parameter = %#v", declaration.Function.ParameterList.Rest) }
				body := declaration.Function.Body
				if body == nil || len(body.List) != 1 { t.Fatalf("async function body = %#v", declaration.Function.Body) }
				expression, ok := body.List[0].(*ast.ExpressionStatement)
				if !ok { t.Fatalf("async function body statement = %T", body.List[0]) }
				if _, ok := expression.Expression.(*ast.AwaitExpression); !ok { t.Fatalf("async function body expression = %T", expression.Expression) }
			},
		},
		{
			source: `export default function* delegated() { yield* source; }`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default { t.Fatalf("default delegated generator export = %#v", statement) }
				declaration, ok := exportNode.Declaration.(*ast.FunctionDeclaration)
				if !ok || declaration.Function == nil { t.Fatalf("default delegated generator declaration = %#v", exportNode.Declaration) }
				function := declaration.Function
				if !function.Generator || function.Async { t.Fatalf("delegated generator flags = async:%v generator:%v", function.Async, function.Generator) }
				if function.Name == nil || string(function.Name.Name) != "delegated" { t.Fatalf("delegated generator name = %#v", function.Name) }
				body := function.Body
				if body == nil || len(body.List) != 1 { t.Fatalf("delegated generator body = %#v", function.Body) }
				expressionStatement, ok := body.List[0].(*ast.ExpressionStatement)
				if !ok { t.Fatalf("delegated generator statement = %T", body.List[0]) }
				yield, ok := expressionStatement.Expression.(*ast.YieldExpression)
				if !ok || !yield.Delegate { t.Fatalf("delegated yield expression = %#v", expressionStatement.Expression) }
				argument, ok := yield.Argument.(*ast.Identifier)
				if !ok || string(argument.Name) != "source" { t.Fatalf("delegated yield argument = %#v", yield.Argument) }
			},
		},
		{
			source: `export default async function* stream({items: [first = fallback, ...remaining]}, ...rest) { yield first; }`,
			check: func(t *testing.T, statement ast.Statement) {
				exportNode, ok := statement.(*ast.ExportDeclaration)
				if !ok || !exportNode.Default { t.Fatalf("default async generator export = %#v", statement) }
				declaration, ok := exportNode.Declaration.(*ast.FunctionDeclaration)
				if !ok || declaration.Function == nil { t.Fatalf("default async generator declaration = %#v", exportNode.Declaration) }
				function := declaration.Function
				if !function.Async || !function.Generator { t.Fatalf("async generator flags = async:%v generator:%v", function.Async, function.Generator) }
				if function.Name == nil || string(function.Name.Name) != "stream" { t.Fatalf("async generator name = %#v", function.Name) }
				if function.ParameterList == nil || len(function.ParameterList.List) != 1 { t.Fatalf("async generator parameters = %#v", function.ParameterList) }
				object, ok := function.ParameterList.List[0].Target.(*ast.ObjectPattern)
				if !ok || len(object.Properties) != 1 { t.Fatalf("async generator object parameter = %#v", function.ParameterList.List[0].Target) }
				property, ok := object.Properties[0].(*ast.PropertyKeyed)
				if !ok { t.Fatalf("async generator keyed parameter = %T", object.Properties[0]) }
				array, ok := property.Value.(*ast.ArrayPattern)
				if !ok || len(array.Elements) != 1 || array.Rest == nil { t.Fatalf("async generator nested array parameter = %#v", property.Value) }
				arrayRest, ok := array.Rest.(*ast.Identifier)
				if !ok || string(arrayRest.Name) != "remaining" { t.Fatalf("async generator array rest = %#v", array.Rest) }
				assignment, ok := array.Elements[0].(*ast.AssignExpression)
				if !ok { t.Fatalf("async generator default parameter = %T", array.Elements[0]) }
				first, ok := assignment.Left.(*ast.Identifier)
				if !ok || string(first.Name) != "first" { t.Fatalf("async generator first binding = %#v", assignment.Left) }
				fallback, ok := assignment.Right.(*ast.Identifier)
				if !ok || string(fallback.Name) != "fallback" { t.Fatalf("async generator fallback = %#v", assignment.Right) }
				functionRest, ok := function.ParameterList.Rest.(*ast.Identifier)
				if !ok || string(functionRest.Name) != "rest" { t.Fatalf("async generator rest parameter = %#v", function.ParameterList.Rest) }
				body := function.Body
				if body == nil || len(body.List) != 1 { t.Fatalf("async generator body = %#v", function.Body) }
				yieldStatement, ok := body.List[0].(*ast.ExpressionStatement)
				if !ok { t.Fatalf("async generator body statement = %T", body.List[0]) }
				yield, ok := yieldStatement.Expression.(*ast.YieldExpression)
				if !ok || yield.Delegate { t.Fatalf("async generator yield expression = %#v", yieldStatement.Expression) }
				yieldArgument, ok := yield.Argument.(*ast.Identifier)
				if !ok || string(yieldArgument.Name) != "first" { t.Fatalf("async generator yield argument = %#v", yield.Argument) }
			},
		},
	}

	for _, test := range tests {
		_, program, err := testParse(test.source)
		if err != nil { t.Fatalf("parse %q: %v", test.source, err) }
		if len(program.Body) != 1 { t.Fatalf("parse %q produced %d statements", test.source, len(program.Body)) }
		test.check(t, program.Body[0])
	}
}

func TestParseModuleDuplicateBindingsAndExports(t *testing.T) {
	tests := []struct {
		name string
		source string
		want string
	}{
		{
			name: "duplicate local named import",
			source: `import { value, other as value } from "./duplicate-import.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "duplicate default and namespace import",
			source: `import value, * as value from "./duplicate-import.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "duplicate default and named import",
			source: `import value, { other as value } from "./duplicate-import.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "duplicate namespace and named import",
			source: `import * as value, { other as value } from "./duplicate-import.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "duplicate binding across import declarations",
			source: `import { value } from "./first.js"; import { other as value } from "./second.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with earlier lexical declaration",
			source: `const value = 1; import { other as value } from "./second.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier var declaration conflicts with later import",
			source: `var value = 1; import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier destructured lexical declaration conflicts with later import",
			source: `const { nested: value } = source; import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with later lexical declaration",
			source: `import { value } from "./first.js"; const value = 1;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with function declaration",
			source: `import { value } from "./first.js"; function value() {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier function declaration conflicts with later import",
			source: `function value() {} import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier class declaration conflicts with later import",
			source: `class value {} import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with destructured declaration",
			source: `import { value } from "./first.js"; const { nested: value } = source;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in nested block",
			source: `import { value } from "./first.js"; if (true) { var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in loop initializer",
			source: `import { value } from "./first.js"; for (var value = 0; value < 1; value++) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in for body",
			source: `import { value } from "./first.js"; for (;;) { var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in for-in body",
			source: `import { value } from "./first.js"; for (const item in source) { var value = item; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in for-of body",
			source: `import { value } from "./first.js"; for (const item of source) { var value = item; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in switch clause",
			source: `import { value } from "./first.js"; switch (key) { case 1: var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in switch default clause",
			source: `import { value } from "./first.js"; switch (key) { default: var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in later switch clause",
			source: `import { value } from "./first.js"; switch (key) { case 1: break; case 2: var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in switch clause",
			source: `import { value } from "./first.js"; switch (key) { case 1: consume(); var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in nested array pattern default",
			source: `import { value } from "./first.js"; if (true) { var [value = fallback] = source; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in loop object pattern default",
			source: `import { value } from "./first.js"; for (var { nested: value = fallback } = source; false;) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in nested rest pattern",
			source: `import { value } from "./first.js"; if (true) { var { nested: [...value] } = source; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in object pattern rest binding",
			source: `import { value } from "./first.js"; if (true) { var { item, ...value } = source; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in for-in object pattern default",
			source: `import { value } from "./first.js"; for (var { nested: value = fallback } in source) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in for-of array pattern default",
			source: `import { value } from "./first.js"; for (var [value = fallback] of source) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in try body",
			source: `import { value } from "./first.js"; try { var value = 1; } catch (error) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in catch body",
			source: `import { value } from "./first.js"; try {} catch (error) { var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in finally body",
			source: `import { value } from "./first.js"; try {} catch (error) {} finally { var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in try body",
			source: `import { value } from "./first.js"; try { consume(); var value = 1; } catch (error) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in catch body",
			source: `import { value } from "./first.js"; try {} catch (error) { consume(); var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in finally body",
			source: `import { value } from "./first.js"; try {} catch (error) {} finally { consume(); var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var under labelled statement",
			source: `import { value } from "./first.js"; outer: { var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement under labelled block",
			source: `import { value } from "./first.js"; outer: { consume(); var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in if consequent",
			source: `import { value } from "./first.js"; if (condition) { consume(); var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in while body",
			source: `import { value } from "./first.js"; while (condition) { var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in do-while body",
			source: `import { value } from "./first.js"; do { var value = 1; } while (condition);`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in with body",
			source: `import { value } from "./first.js"; with (scope) { var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in if alternate",
			source: `import { value } from "./first.js"; if (condition) {} else { var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in if alternate",
			source: `import { value } from "./first.js"; if (condition) {} else { consume(); var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in while body",
			source: `import { value } from "./first.js"; while (condition) { consume(); var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in do-while body",
			source: `import { value } from "./first.js"; do { consume(); var value = 1; } while (condition);`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in with body",
			source: `import { value } from "./first.js"; with (scope) { consume(); var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in for body",
			source: `import { value } from "./first.js"; for (;;) { consume(); var value = 1; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in for-in body",
			source: `import { value } from "./first.js"; for (const item in source) { consume(); var value = item; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var after statement in for-of body",
			source: `import { value } from "./first.js"; for (const item of source) { consume(); var value = item; }`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in unbraced if consequent",
			source: `import { value } from "./first.js"; if (condition) var value = 1;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in unbraced if alternate",
			source: `import { value } from "./first.js"; if (condition) {} else var value = 1;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in unbraced while body",
			source: `import { value } from "./first.js"; while (condition) var value = 1;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in unbraced do-while body",
			source: `import { value } from "./first.js"; do var value = 1; while (condition);`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in unbraced for body",
			source: `import { value } from "./first.js"; for (;;) var value = 1;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in unbraced for-in body",
			source: `import { value } from "./first.js"; for (const item in source) var value = item;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in unbraced for-of body",
			source: `import { value } from "./first.js"; for (const item of source) var value = item;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in unbraced with body",
			source: `import { value } from "./first.js"; with (scope) var value = 1;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in unbraced labelled statement",
			source: `import { value } from "./first.js"; outer: var value = 1;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in labelled for initializer",
			source: `import { value } from "./first.js"; outer: for (var value = 0; value < 1; value++) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with var in nested labelled for-in initializer",
			source: `import { value } from "./first.js"; outer: inner: for (var value in source) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with destructured var in labelled for-of initializer",
			source: `import { value } from "./first.js"; outer: for (var { nested: value } of source) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with nested array rest var in for-in initializer",
			source: `import { value } from "./first.js"; for (var { nested: [first, ...value] } in source) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with nested defaulted var in for-of initializer",
			source: `import { value } from "./first.js"; for (var [first, { nested: value = fallback }] of source) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with object rest var in for-of initializer",
			source: `import { value } from "./first.js"; for (var { nested, ...value } of source) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with nested shorthand default var in for-in initializer",
			source: `import { value } from "./first.js"; for (var { [key]: { value = fallback } } in source) {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with array destructured var in unbraced if body",
			source: `import { value } from "./first.js"; if (condition) var [value] = source;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with nested object destructured var in unbraced while body",
			source: `import { value } from "./first.js"; while (condition) var { nested: { item: value } } = source;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with object shorthand var in unbraced for body",
			source: `import { value } from "./first.js"; for (;;) var { value } = source;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with rest destructured var in unbraced labelled body",
			source: `import { value } from "./first.js"; outer: var { item, ...value } = source;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with array destructured var in unbraced for-in body",
			source: `import { value } from "./first.js"; for (const key in source) var [value] = key;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with object rest var in unbraced for-of body",
			source: `import { value } from "./first.js"; for (const item of source) var { nested, ...value } = item;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with defaulted destructured var in unbraced do-while body",
			source: `import { value } from "./first.js"; do var { nested: value = fallback } = source; while (condition);`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier exported lexical declaration conflicts with later import",
			source: `export const value = 1; import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier exported destructured var declaration conflicts with later import",
			source: `export var { nested: value } = source; import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier exported destructured let declaration conflicts with later import",
			source: `export let { nested: value } = source; import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier exported destructured const declaration conflicts with later import",
			source: `export const [value] = source; import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier exported function declaration conflicts with later import",
			source: `export function value() {} import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier exported class declaration conflicts with later import",
			source: `export class value {} import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier named default-exported function conflicts with later import",
			source: `export default function value() {} import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier named default-exported async function conflicts with later import",
			source: `export default async function value() {} import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier named default-exported class conflicts with later import",
			source: `export default class value {} import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier named default-exported generator conflicts with later import",
			source: `export default function* value() {} import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "earlier named default-exported async generator conflicts with later import",
			source: `export default async function* value() {} import { value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with exported lexical declaration",
			source: `import { value } from "./first.js"; export const value = 1;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with exported function declaration",
			source: `import { value } from "./first.js"; export function value() {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with exported class declaration",
			source: `import { value } from "./first.js"; export class value {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with exported destructured var declaration",
			source: `import { value } from "./first.js"; export var { nested: value } = source;`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with named default-exported function",
			source: `import { value } from "./first.js"; export default function value() {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with named default-exported async function",
			source: `import { value } from "./first.js"; export default async function value() {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with named default-exported class",
			source: `import { value } from "./first.js"; export default class value {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with named default-exported generator",
			source: `import { value } from "./first.js"; export default function* value() {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "import conflicts with named default-exported async generator",
			source: `import { value } from "./first.js"; export default async function* value() {}`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "anonymous default-exported function does not declare local binding",
			source: `import { value } from "./first.js"; export default function() {}`,
		},
		{
			name: "anonymous default-exported class does not declare local binding",
			source: `import { value } from "./first.js"; export default class {}`,
		},
		{
			name: "anonymous default-exported async function does not declare local binding",
			source: `import { value } from "./first.js"; export default async function() {}`,
		},
		{
			name: "anonymous default-exported generator does not declare local binding",
			source: `import { value } from "./first.js"; export default function*() {}`,
		},
		{
			name: "anonymous default-exported async generator does not declare local binding",
			source: `import { value } from "./first.js"; export default async function*() {}`,
		},
		{
			name: "function-local var does not conflict with import",
			source: `import { value } from "./first.js"; function nested() { var value = 1; }`,
		},
		{
			name: "arrow-function-local var does not conflict with import",
			source: `import { value } from "./first.js"; const nested = () => { var value = 1; };`,
		},
		{
			name: "async-function-local var does not conflict with import",
			source: `import { value } from "./first.js"; async function nested() { var value = 1; }`,
		},
		{
			name: "generator-local var does not conflict with import",
			source: `import { value } from "./first.js"; function* nested() { var value = 1; }`,
		},
		{
			name: "async-generator-local var does not conflict with import",
			source: `import { value } from "./first.js"; async function* nested() { var value = 1; }`,
		},
		{
			name: "class-static-block var does not conflict with import",
			source: `import { value } from "./first.js"; class Example { static { var value = 1; } }`,
		},
		{
			name: "function-local var inside module-level conditional does not conflict with import",
			source: `import { value } from "./first.js"; if (condition) { function nested() { var value = 1; } }`,
		},
		{
			name: "generator-local var inside module-level loop does not conflict with import",
			source: `import { value } from "./first.js"; while (condition) { function* nested() { var value = 1; } }`,
		},
		{
			name: "class static-block var inside module-level conditional does not conflict with import",
			source: `import { value } from "./first.js"; if (condition) { class Example { static { var value = 1; } } }`,
		},
		{
			name: "class-method var inside module-level switch does not conflict with import",
			source: `import { value } from "./first.js"; switch (key) { case 1: class Example { method() { var value = 1; } } }`,
		},
		{
			name: "class-method-local var does not conflict with import",
			source: `import { value } from "./first.js"; class Example { method() { var value = 1; } }`,
		},
		{
			name: "namespace and named imports cannot be combined",
			source: `import * as namespace, { value } from "./invalid-mixed-import.js";`,
			want: `Namespace import cannot be combined with named imports`,
		},
		{
			name: "named binding in invalid namespace import is registered for later collision",
			source: `import * as namespace, { value } from "./invalid-mixed-import.js"; import { other as value } from "./later.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "duplicate exported name in one specifier list",
			source: `export { first as shared, second as shared };`,
			want: `Duplicate export name "shared"`,
		},
		{
			name: "duplicate namespace re-export name",
			source: `export * as api from "./first.js"; export * as api from "./second.js";`,
			want: `Duplicate export name "api"`,
		},
		{
			name: "keyword namespace re-export name default is valid",
			source: `export * as default from "./first.js";`,
		},
		{
			name: "keyword namespace re-export name class is valid",
			source: `export * as class from "./first.js";`,
		},
		{
			name: "keyword namespace re-export collides with named re-export",
			source: `export * as default from "./first.js"; export { item as default } from "./second.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "same re-export source name with distinct public aliases is valid",
			source: `export { item as first, item as second } from "./source.js";`,
		},
		{
			name: "same re-export source name across declarations with distinct aliases is valid",
			source: `export { item as first } from "./first.js"; export { item as second } from "./second.js";`,
		},
		{
			name: "duplicate public name across re-export declarations",
			source: `export { first as shared } from "./first.js"; export { second as shared } from "./second.js";`,
			want: `Duplicate export name "shared"`,
		},
		{
			name: "duplicate public name between local export and re-export",
			source: `export { local as shared }; export { remote as shared } from "./remote.js";`,
			want: `Duplicate export name "shared"`,
		},
		{
			name: "duplicate default import binding across declarations",
			source: `import value from "./first.js"; import value from "./second.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "default import binding conflicts with named import in later declaration",
			source: `import value from "./first.js"; import { other as value } from "./second.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "default import binding conflicts with namespace import in later declaration",
			source: `import value from "./first.js"; import * as value from "./second.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "named import binding conflicts with default import in later declaration",
			source: `import { value } from "./first.js"; import value from "./second.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "namespace import binding conflicts with default import in later declaration",
			source: `import * as value from "./first.js"; import value from "./second.js";`,
			want: `Duplicate import binding "value"`,
		},
		{
			name: "same imported name with distinct local aliases is valid",
			source: `import { item as first, item as second } from "./aliases.js";`,
		},
		{
			name: "re-exported name may match an imported local binding",
			source: `import { value } from "./first.js"; export { other as value } from "./second.js";`,
		},
		{
			name: "re-export local name does not conflict with imported binding",
			source: `import { remote } from "./first.js"; export { remote as public } from "./second.js";`,
		},
		{
			name: "same local export under distinct names is valid",
			source: `export { local as first, local as second };`,
		},
		{
			name: "duplicate exported name across declarations",
			source: `export const value = 1; export { value as value };`,
			want: `Duplicate export name "value"`,
		},
		{
			name: "duplicate exported name when local specifier appears first",
			source: `export { value as shared }; export const shared = value;`,
			want: `Duplicate export name "shared"`,
		},
		{
			name: "duplicate exported name across named declaration forms",
			source: `export function shared() {} export class shared {}`,
			want: `Duplicate export name "shared"`,
		},
		{
			name: "duplicate exported name between namespace and local specifier",
			source: `export * as api from "./first.js"; export { local as api };`,
			want: `Duplicate export name "api"`,
		},
		{
			name: "duplicate exported name from object destructuring binding",
			source: `export const { nested: shared } = source; export { other as shared };`,
			want: `Duplicate export name "shared"`,
		},
		{
			name: "duplicate exported name from object shorthand binding",
			source: `export const { shared } = source; export { other as shared };`,
			want: `Duplicate export name "shared"`,
		},
		{
			name: "duplicate exported name from array rest binding",
			source: `export const [first, ...rest] = source; export { other as rest };`,
			want: `Duplicate export name "rest"`,
		},
		{
			name: "duplicate exported name from nested destructuring binding",
			source: `export const { nested: [first, { value: shared }] } = source; export { other as shared };`,
			want: `Duplicate export name "shared"`,
		},
		{
			name: "duplicate exported name from nested defaulted destructuring binding",
			source: `export const { nested: [first, { value = fallback }] } = source; export { other as value };`,
			want: `Duplicate export name "value"`,
		},
		{
			name: "default initializer identifier is not an exported binding",
			source: `export const { value = shared } = source; export { other as shared };`,
		},
		{
			name: "computed property key identifier is not an exported binding",
			source: `export const { [shared]: value } = source; export { other as shared };`,
		},
		{
			name: "nested array default initializer identifier is not an exported binding",
			source: `export const { nested: [value = shared] } = source; export { other as shared };`,
		},
		{
			name: "computed key is ignored while nested property value binding is exported",
			source: `export const { [shared]: { value = fallback } } = source; export { other as value };`,
			want: `Duplicate export name "value"`,
		},
		{
			name: "duplicate default name between default export and named specifier",
			source: `export default 1; export { other as default };`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default name when named specifier appears first",
			source: `export { other as default }; export default 1;`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default name between named function export and default export",
			source: `export default function named() {} export { other as default };`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "keyword-named default re-export",
			source: `export { default } from "./source.js";`,
		},
		{
			name: "keyword-named re-export alias",
			source: `export { class as default } from "./source.js";`,
		},
		{
			name: "reserved word is not a local export binding",
			source: `export { default };`,
			want: `Local export name must be a binding identifier`,
		},
		{
			name: "duplicate default export before named default generator",
			source: `export default 2; export default function* value() {}`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default export before named default async generator",
			source: `export default 2; export default async function* value() {}`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export before anonymous default function",
			source: `export * as default from "./earlier.js"; export default function () {}`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate anonymous default function before namespace re-export",
			source: `export default function () {}; export * as default from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export before anonymous async function",
			source: `export * as default from "./earlier.js"; export default async function () {}` ,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate anonymous async function before namespace re-export",
			source: `export default async function () {}; export * as default from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export before anonymous generator",
			source: `export * as default from "./earlier.js"; export default function* () {}` ,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate anonymous generator before namespace re-export",
			source: `export default function* () {}; export * as default from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export before anonymous async generator",
			source: `export * as default from "./earlier.js"; export default async function* () {}` ,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate anonymous async generator before namespace re-export",
			source: `export default async function* () {}; export * as default from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export before anonymous default class",
			source: `export * as default from "./earlier.js"; export default class {}`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate anonymous default class before namespace re-export",
			source: `export default class {}; export * as default from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export before default expression",
			source: `export * as default from "./earlier.js"; export default 2;`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default expression before namespace re-export",
			source: `export default 2; export * as default from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export before named default generator",
			source: `export * as default from "./earlier.js"; export default function* value() {}`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export before named default async generator",
			source: `export * as default from "./earlier.js"; export default async function* value() {}`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export after named default generator",
			source: `export default function* value() {} export * as default from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default namespace re-export after named default async generator",
			source: `export default async function* value() {} export * as default from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default re-export before named default generator",
			source: `export { item as default } from "./earlier.js"; export default function* value() {}`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default re-export before named default async generator",
			source: `export { item as default } from "./earlier.js"; export default async function* value() {}`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default re-export after named default generator",
			source: `export default function* value() {} export { item as default } from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default re-export after named default async generator",
			source: `export default async function* value() {} export { item as default } from "./later.js";`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default export after named default generator",
			source: `export default function* value() {} export default 2;`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default export after named default async generator",
			source: `export default async function* value() {} export default 2;`,
			want: `Duplicate export name "default"`,
		},
		{
			name: "duplicate default export",
			source: `export default 1; export default 2;`,
			want: `Duplicate export name "default"`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := testParse(test.source)
			if test.want == "" {
				if err != nil {
					t.Fatalf("parse %q: unexpected error: %v", test.source, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("parse %q: expected duplicate-name error", test.source)
			}
			hasExpectedError := false
			switch parseErrors := err.(type) {
			case ErrorList:
				for _, parseError := range parseErrors {
					if strings.Contains(parseError.Error(), test.want) {
						hasExpectedError = true
						break
					}
				}
			default:
				hasExpectedError = strings.Contains(err.Error(), test.want)
			}
			if !hasExpectedError {
				t.Fatalf("parse %q errors = %v, want diagnostic containing %q", test.source, err, test.want)
			}
		})
	}
}



func TestParseModuleExpressionsAndNesting(t *testing.T) {
	_, program, err := testParse(`import("./dynamic.js"); import.meta.url;`)
	if err != nil { t.Fatalf("dynamic import expressions: %v", err) }
	if len(program.Body) != 2 { t.Fatalf("body length = %d, want 2", len(program.Body)) }
	if _, ok := program.Body[0].(*ast.ExpressionStatement); !ok { t.Fatalf("dynamic import parsed as %T", program.Body[0]) }
	if _, ok := program.Body[1].(*ast.ExpressionStatement); !ok { t.Fatalf("import.meta parsed as %T", program.Body[1]) }

	_, _, err = testParse(`function nested() { import "./nested.js"; }`)
	if err == nil { t.Fatal("nested import declaration unexpectedly parsed without an error") }
	_, _, err = testParse(`if (true) export * from "./nested.js";`)
	if err == nil { t.Fatal("nested export declaration unexpectedly parsed without an error") }
}


func TestParseModuleDeclarationsRejectMissingClauses(t *testing.T) {
	tests := []string{
		`import local;`,
		`import { value };`,
		`import * as namespace;`,
		`import local from;`,
		`import "./side-effect.js" from "./second.js";`,
		`export *;`,
		`export * as namespace;`,
		`export default;`,
		`import value, { other as value } from "./duplicate-import.js";`,
		`import { value, other as value } from "./duplicate-import.js";`,
		`import value, * as value from "./duplicate-import.js";`,
		`export { value as publicName, other as publicName };`,
		`export { first as publicName }; export { second as publicName };`,
		`export const publicName = 1; export { other as publicName };`,
		`export function publicName() {} export { other as publicName };`,
		`export const { publicName } = source; export { other as publicName };`,
		`export let [publicName] = source; export { other as publicName };`,
		`export const { nested: [publicName] } = source; export { other as publicName };`,
		`export const { ...publicName } = source; export { other as publicName };`,
		`export const [...publicName] = source; export { other as publicName };`,
		`export const { nested: { publicName } } = source; export { other as publicName };`,
		`export * as publicName from "./namespace.js"; export { other as publicName };`,
		`export { other as default }; export default 1;`,
		`export { other as default }; export default function namedDefault() {}`,
		`export default class DefaultClass {} export { other as default };`,
		`export default function firstDefault() {} export default class SecondDefault {}`,
		`export { other as publicName }; export class publicName {}`,
		`export const { publicName = fallback } = source; export { other as publicName };`,
		`export const { nested: publicName = fallback } = source; export { other as publicName };`,
		`export const [publicName = fallback] = source; export { other as publicName };`,
		`export const { key: localName, [computed]: computedName, ...restName } = source; export { localName, computedName, restName };`,
		`export const [firstName, ...remainingNames] = source; export { firstName, remainingNames };`,
		`export default (...rest,) => rest;`,
		`export default (...rest, next) => rest;`,
		`function collect(...rest, next) {}`,
		`export default (...rest = fallback) => rest;`,
		`function collect(...rest = fallback) {}`,
		`export default 1; export default 2;`,
		`import { default } from "./reserved.js";`,
		`import { class } from "./reserved-keyword.js";`,
		`import default from "./reserved-default-binding.js";`,
		`import class from "./reserved-class-binding.js";`,
		`import { class as default } from "./reserved-keyword-alias.js";`,
		`import { default as class } from "./reserved-local-alias.js";`,
		`import * as class from "./reserved-namespace-binding.js";`,
		`export { class };`,
		`import { value,, other } from "./duplicate-comma.js";`,
		`export { value,, other };`,
		`import value, * as namespace, { other } from "./mixed.js";`,
		`import value { other } from "./missing-default-comma.js";`,
		`import value * as namespace from "./missing-namespace-comma.js";`,
		`import value, from "./missing-import-clause.js";
		`import * as namespace, { value }`,
		`import * as namespace, { value as`,
		`import * as namespace, { value,`,`,
		`export { default };`,
	}
	for _, source := range tests {
		t.Run(source, func(t *testing.T) {
			_, _, err := testParse(source)
			if err == nil {
				t.Fatalf("invalid module declaration parsed without an error: %s", source)
			}
		})
	}
}

func TestParseModuleSpecifierTrailingCommas(t *testing.T) {
	for _, source := range []string{
		`import { value, } from "./trailing-import.js";`,
		`export { value, };`,
	} {
		if _, _, err := testParse(source); err != nil {
			t.Errorf("parse %q: %v", source, err)
		}
	}
}

func TestParseDefaultExportDeclarationAST(t *testing.T) {
	tests := []struct {
		source string
		check  func(*testing.T, ast.Statement)
	}{
		{
			source: `export default function internalName() {}`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default {
					t.Fatalf("default export = %#v", statement)
				}
				if _, ok := node.Declaration.(*ast.FunctionDeclaration); !ok {
					t.Fatalf("default function declaration = %T", node.Declaration)
				}
			},
		},
		{
			source: `export default class InternalClass {}`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default {
					t.Fatalf("default export = %#v", statement)
				}
				if _, ok := node.Declaration.(*ast.ClassDeclaration); !ok {
					t.Fatalf("default class declaration = %T", node.Declaration)
				}
			},
		},
		{
			source: `export default async function internalAsyncName() {}`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default {
					t.Fatalf("default export = %#v", statement)
				}
				if _, ok := node.Declaration.(*ast.FunctionDeclaration); !ok {
					t.Fatalf("default async function declaration = %T", node.Declaration)
				}
			},
		},
		{
			source: `export default function* generatorName() {}`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default { t.Fatalf("default export = %#v", statement) }
				declaration, ok := node.Declaration.(*ast.FunctionDeclaration)
				if !ok { t.Fatalf("default generator declaration = %T", node.Declaration) }
				if !declaration.Function.Generator || declaration.Function.Async { t.Fatalf("generator flags = async:%v generator:%v", declaration.Function.Async, declaration.Function.Generator) }
			},
		},
		{
			source: `export default async function* asyncGeneratorName() {}`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default { t.Fatalf("default export = %#v", statement) }
				declaration, ok := node.Declaration.(*ast.FunctionDeclaration)
				if !ok { t.Fatalf("default async generator declaration = %T", node.Declaration) }
				if !declaration.Function.Generator || !declaration.Function.Async { t.Fatalf("async generator flags = async:%v generator:%v", declaration.Function.Async, declaration.Function.Generator) }
			},
		},
		{
			source: `export default function*() {}`,
			check: func(t *testing.T, statement ast.Statement) {
				node := statement.(*ast.ExportDeclaration)
				declaration, ok := node.Declaration.(*ast.FunctionDeclaration)
				if !ok || declaration.Function.Name != nil || !declaration.Function.Generator { t.Fatalf("anonymous generator declaration = %#v", node.Declaration) }
			},
		},
		{
			source: `export default async function*() {}`,
			check: func(t *testing.T, statement ast.Statement) {
				node := statement.(*ast.ExportDeclaration)
				declaration, ok := node.Declaration.(*ast.FunctionDeclaration)
				if !ok || declaration.Function.Name != nil || !declaration.Function.Generator || !declaration.Function.Async { t.Fatalf("anonymous async generator declaration = %#v", node.Declaration) }
			},
		},
		{
			source: `export default class Derived extends Base {}`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default { t.Fatalf("default export = %#v", statement) }
				declaration, ok := node.Declaration.(*ast.ClassDeclaration)
				if !ok { t.Fatalf("default derived class declaration = %T", node.Declaration) }
				if declaration.Class.SuperClass == nil { t.Fatal("default derived class has no superclass") }
			},
		},
		{
			source: `export default 42;`,
			check: func(t *testing.T, statement ast.Statement) {
				node, ok := statement.(*ast.ExportDeclaration)
				if !ok || !node.Default {
					t.Fatalf("default export = %#v", statement)
				}
				if _, ok := node.Declaration.(*ast.ExpressionStatement); !ok {
					t.Fatalf("default expression = %T", node.Declaration)
				}
			},
		},
	}
	for _, test := range tests {
		_, program, err := testParse(test.source)
		if err != nil {
			t.Fatalf("parse %q: %v", test.source, err)
		}
		if len(program.Body) != 1 {
			t.Fatalf("parse %q produced %d statements", test.source, len(program.Body))
		}
		test.check(t, program.Body[0])
	}
}

func TestParseExportDeclarationAndDefaultFunction(t *testing.T) {
	for _, source := range []string{
		`export const value = 1;`,
		`export const { publicName: localName } = source; export { other as publicName };`,
		`export const { [publicName]: localName } = source; export { other as publicName };`,


		`export function value() { return 1; }`,
		`export default function value() { return 1; }`,
		`export default class Value {}`,
		`export default function internalName() {} export { other as publicName };`,
		`export default class InternalClass {} export const publicName = 1;`,
		`export default function() {} export const publicName = 1;`,
		`export default class {} export const publicName = 1;`,
		`export default async function internalAsyncName() {} export const publicName = 1;`,
		`export default async function() {} export const publicName = 1;`,
		`export default function* generatorName() {} export const publicName = 1;`,
		`export default async function* asyncGeneratorName() {} export const publicName = 1;`,
		`export default class Derived extends Base {} export const publicName = 1;`,
		`export default function*() {} export const publicName = 1;`,
		`export default async function*() {} export const publicName = 1;`,
		`export default async (value) => value; export const publicName = 1;`,
		`export default async (value) => { await value; }; export const publicName = 1;`,
		`export default async value => await value; export const publicName = 1;`,
		`export default (...[first, ...remaining]) => first; export const publicName = 1;`,
		`export default async (first, ...rest) => await first; export const publicName = 1;`,
		`export default async value => value; export const publicName = 1;`,
		`export default async (value); export const publicName = 1;`,
	} {
		if _, _, err := testParse(source); err != nil {
			t.Errorf("parse %q: %v", source, err)
		}
	}
}

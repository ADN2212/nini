package lexer

import (
	"github.com/ADN2212/nini/token"
	"strconv"
)

type lexer struct {
	src     []rune //este es el texto del codigo fuente, recuerda que una string es un slice de runes.
	tokens  []token.Token
	err     error
	start   int
	current int
	line    int
}

func ScanTokens(sourceCode string) ([]token.Token, error) {
	lexer := lexer{src: []rune(sourceCode)}

	for !lexer.isAtEnd() {
		lexer.start = lexer.current
		lexer.scanNextToken() //se escanea un token a la vez
		if lexer.err != nil {
			return []token.Token{}, lexer.err //early return para mantener las cosas simples
		}
	}

	lexer.tokens = append(lexer.tokens, token.Token{
		Type:    token.EOF,
		Lexeme:  "",
		Literal: nil,
		Line:    lexer.line,
	})

	return lexer.tokens, nil
}

func (l *lexer) isAtEnd() bool {
	return l.current >= len(l.src)
}

func (l *lexer) scanNextToken() {

	char := l.advance()

	switch char {
	case '(':
		l.addToken(token.LeftParen, nil) //algunos tokens no tienen valor literal
	case ')':
		l.addToken(token.RightParen, nil)
	case '{':
		l.addToken(token.LeftBrace, nil)
	case '}':
		l.addToken(token.RightBrace, nil)
	case ',':
		l.addToken(token.Comma, nil)
	case '.':
		l.addToken(token.Dot, nil)
	case '-':
		l.addToken(token.Minus, nil)
	case '+':
		l.addToken(token.Plus, nil)
	case ';':
		l.addToken(token.Semicolon, nil)
	case '*':
		l.addToken(token.Star, nil)
	case '%':
		l.addToken(token.Mod, nil)
	case '^':
		l.addToken(token.Hat, nil)

	//en nini usare "no" para hacer negacioens
	case '!':
		if l.match('=') {
			l.addToken(token.BangEqual, nil)
		} else {
			l.err = ErrUnexpectedCharacter //el bang solo no es un caracter permitido.
		}
	case '=':
		if l.match('=') {
			l.addToken(token.EqualEqual, nil)
		} else {
			l.addToken(token.Equal, nil)
		}

	case '<':
		if l.match('=') {
			l.addToken(token.LessEqual, nil)
		} else {
			l.addToken(token.Less, nil)
		}

	case '>':
		if l.match('=') {
			l.addToken(token.GreaterEqual, nil)
		} else {
			l.addToken(token.Greater, nil)
		}
	case '/':
		// If you encounter two slashes in a row, consume a comment until the end of the line
		//observeces como estos dos metodos no agregan ningun token
		//esto es porque al interprete no le importan los comentarios, osea, estos no participan en la ejecuion de codigo.
		if l.match('/') {
			l.consumeLineComment()
			break
		}
		//no multiline comments por ahora.
		l.addToken(token.Slash, nil)
	case ' ', '\r', '\t':
		//Ignorar todos los espacios en blanco
	case '\n':
		l.line++ //si encuetra un salto de linea se limita a sumar uno a la linea

	case '"':
		l.scanString()
	default:
		if isDigit(char) {
			l.scanNumber()
		} else if isAlpha(char) {
			l.scanIdentifier()
		} else {
			l.err = ErrUnexpectedCharacter
		}

	}
}

// Los indentificadores son los tokens que sirven para
// nombrar variables, ej: num, hola10
func (l *lexer) scanIdentifier() {

	for isAlphaNumeric(l.peek()) {
		l.advance()
	}

	//si es una palabra clave agregar ese token como tal
	text := string(l.src[l.start:l.current])
	if t, ok := keywords[text]; ok {
		l.addToken(t, nil) //las palabras claves no tienen valor asignado
		return
	}

	//de lo contrario lo agregamos como identifier
	//look estos no tienen valor definido
	l.addToken(token.Identifier, nil) //los identificadores si, pero no en esta estapa
}

// como peek pero ve el que le sigue al siguiente
func (l *lexer) peekNext() rune {
	next := l.current + 1
	//si se cumple esto es porque que esta al final del file (o de la linea)
	if next >= len(l.src) {
		return 0
	}
	return l.src[next]
}

func (l *lexer) scanNumber() {

	//consumir todos los digitos
	for isDigit(l.peek()) {
		l.advance()
	}

	//si encuentra un punto y el caracter siguiente es un digito
	//entonces estamos frete a un rual, ej: 5.55
	if l.peek() == '.' && isDigit(l.peekNext()) {
		// consume the dot
		l.advance()
		//otra vez consumir todos los digitos encontrados.
		for isDigit(l.peek()) {
			l.advance()
		}
	}

	//finalmente toma el string (ej: "4.65") y lo parsea a flotante
	text := string(l.src[l.start:l.current])
	num, err := strconv.ParseFloat(text, 64)
	if err != nil {
		l.err = ErrInvalidNumberLiteral
		return
	}
	//al final agrega un token de tipo num
	l.addToken(token.Number, num)
}

// esta funcion toma el caracter al que se apunta actualmente
// luego da un paso hacia adelante
// current es el siguiente caracter a consumir, no el ultimo que se consumio
func (l *lexer) advance() rune {
	result := l.src[l.current]
	l.current = l.current + 1
	return result
}

func (l *lexer) addToken(t token.TokenType, literal any) {
	//Aqui se esta extrayendo del sub string que nombra el token, ej: "variable"
	lexeme := string(l.src[l.start:l.current])
	l.tokens = append(l.tokens, token.Token{
		Type:    t,
		Lexeme:  lexeme,
		Literal: literal,
		Line:    l.line,
	})
}

// Esta funcion sirve para detectar tokens compuestos como !=, >=, == etc
// al hallar por ejemplo un !, antes de concluir que es un not, debemos comprobar que no sea un !=
// lo mismo con > para >= y < para <=
func (l *lexer) match(expected rune) bool {
	if l.isAtEnd() {
		return false
	}
	if l.src[l.current] != expected {
		return false
	}
	l.current = l.current + 1
	return true
}

func (l *lexer) consumeLineComment() {
	//esto es como un while,
	//mientras el token siguiente no sea un salto de linea (o el final del file) se seguira consumiento el siguiente carracter
	for l.peek() != '\n' && !l.isAtEnd() {
		l.advance()
	}
}

// este metodo "chekea" el caracter siguiente pero no lo consume
func (l *lexer) peek() rune {
	if l.isAtEnd() {
		return 0
	}
	return l.src[l.current]
}

func (l *lexer) scanString() {
	//agregar caracteres al string hasta que se encuente el cierre "
	//o que se llegue al final del file
	for l.peek() != '"' && !l.isAtEnd() {
		//esto es para soportar saltos de linea dentro de los strings (no se que tan buena idea sea)
		if l.peek() == '\n' {
			l.line++
		}
		l.advance()
	}

	if l.isAtEnd() {
		l.err = ErrUnterminatedString
		return
	}

	l.advance()
	//fmt.Println("Despues del segundo advance ...")
	//agarra el subslice y lo transforma en string.
	value := string(l.src[l.start+1 : l.current-1])
	l.addToken(token.String, value) //genera el token corrspondente
}

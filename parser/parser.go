package parser

import (
	"errors"
	"github.com/ADN2212/nini/ast"
	"github.com/ADN2212/nini/token"
)

type parser struct {
	tokens  []token.Token
	current int //este es el indice del token actual
	err     error
}

func Parse(tokens []token.Token) ([]ast.Stmt, error) {
	statements := []ast.Stmt{}
	parser := parser{tokens: tokens}

	for !parser.isAtEnd() {
		newStmt := parser.declaration()
		if parser.err != nil {
			return []ast.Stmt{}, parser.err
		}
		statements = append(statements, newStmt)
	}
	return statements, nil
}

// este es el top del grammar, todo es una declaracion
// sin embargo desde un punto de vista de implementacion todo es un statement
func (p *parser) declaration() ast.Stmt {
	if p.match(token.Var) {
		return p.varDeclaration()
	}
	return p.statement()
}

func (p *parser) varDeclaration() ast.Stmt {
	name := p.consume(token.Identifier, "se espera nombre de vairable")

	var initializer ast.Expr
	if p.match(token.Equal) {
		initializer = p.expression()
	}

	p.consume(token.Semicolon, "se espera ';' despues de una declaracion de variable")
	return ast.NewVarDeclarationStm(name, &initializer)

}

func (p *parser) statement() ast.Stmt {

	if p.match(token.If) {
		return p.ifStatement()
	}

	if p.match(token.Print) {
		expr := p.expression()
		p.consume(token.Semicolon, "Se espera ';' despues del valor")
		return ast.NewPrintStmt(&expr)
	}

	if p.match(token.While) {
		return p.whileStmt()
	}

	//no se si dejar o quitar los bloques a nivel del root del script.
	// if p.match(token.LeftBrace) {
	// 	return ast.NewBlockStmt(p.block())
	// }

	expr := p.expression()
	stmt := ast.NewExprStmt(&expr)
	p.consume(token.Semicolon, "Se espera ';' despues de la expresion")
	return stmt
}

func (p *parser) whileStmt() ast.Stmt {
	p.consume(token.LeftParen, "Se espera un '(' despues de un mientras")
	condition := p.expression()
	p.consume(token.RightParen, "Se espera un ')' al final de la expresion de un mientras")
	//esto hace que forzosamente todo blucle sea seguido por un bloque
	//en caso de decidirlo asi, tendria que hacerlo tambien con las condicionales para mantener la coherencia
	if p.match(token.LeftBrace) {
		body := ast.NewBlockStmt(p.block())
		return ast.NewWhileStmt(&condition, &body)
	}
	p.err = errors.New("Se debe abrir un bloque para despues del ciclo") //crea un nuevo error con esto.
	return ast.Stmt{}
}

func (p *parser) ifStatement() ast.Stmt {
	p.consume(token.LeftParen, "Se espera '(' despues de un si")
	condition := p.expression()
	p.consume(token.RightParen, "Se espera ')' despues de la condicion de un si")

	//esto es para hacer enforzing de que le if statement tenga que estar seguido por un bloque.
	//by the way esto se ve horrible, ve a ver como refactorizarlo luego.
	if p.match(token.LeftBrace) {
		thenBranch := ast.NewBlockStmt(p.block())
		if p.match(token.Else) {
			if p.match(token.LeftBrace) {
				elseBranch := ast.NewBlockStmt(p.block())
				return ast.NewIfStmt(&condition, &thenBranch, &elseBranch)
			} else {
				p.err = errors.New("Se debe abrir un bloque para el 'sino'") //declara un new error con esto.
				return ast.Stmt{}
			}
		}
		return ast.NewIfStmt(&condition, &thenBranch, nil)
	}
	p.err = errors.New("Se debe abrir un bloque para el 'si'") //declara un new error con esto.
	return ast.Stmt{}
}

func (p *parser) block() []ast.Stmt {
	stmts := []ast.Stmt{}
	for !p.check(token.RightBrace) && !p.isAtEnd() {
		stmts = append(stmts, p.declaration())
	}
	p.consume(token.RightBrace, "se espera '}' al final del bloque.")
	return stmts
}

func (p *parser) expression() ast.Expr {
	return p.assignment()
}

func (p *parser) assignment() ast.Expr {
	expr := p.or()
	if p.match(token.Equal) {
		//esta llamanda recursiva sirve para calcular la expresiones que deben hacerce antes de assinar el valor a la variable.
		exprToAssing := p.assignment()
		if expr.Type == ast.VarExpr {
			name := expr.Name
			return ast.NewVarAssingmentExpr(name, &exprToAssing)
		}
		p.err = InvalidAssingmentTargetErr
	}
	return expr
}

func (p *parser) or() ast.Expr {
	expr := p.and()
	for p.match(token.Or) {
		operator := p.previous()
		right := p.and()
		leftExpr := expr.Copy()
		expr = ast.NewBynaryExpr(operator, &leftExpr, &right, ast.LogicalExpr)
	}
	return expr
}

func (p *parser) and() ast.Expr {
	expr := p.equality()
	for p.match(token.And) {
		operator := p.previous()
		right := p.equality()
		leftExpr := expr.Copy()
		expr = ast.NewBynaryExpr(operator, &leftExpr, &right, ast.LogicalExpr)
	}
	return expr
}

func (p *parser) equality() ast.Expr {
	expr := p.comparison()
	for p.match(token.BangEqual, token.EqualEqual) {
		operator := p.previous()
		r := p.comparison()
		leftExpr := expr.Copy()
		expr = ast.NewBynaryExpr(operator, &leftExpr, &r, ast.EqualityExpr)
	}
	return expr
}

func (p *parser) comparison() ast.Expr {
	expr := p.term()
	for p.match(token.Greater, token.GreaterEqual, token.Less, token.LessEqual) {
		operator := p.previous()
		r := p.term()
		leftExpr := expr.Copy()
		expr = ast.NewBynaryExpr(operator, &leftExpr, &r, ast.ComparisonExpr)
	}
	return expr
}

func (p *parser) term() ast.Expr {
	expr := p.factor()
	for p.match(token.Minus, token.Plus) {
		operator := p.previous()
		r := p.factor()
		//esto es para evitar la creacion de un loop
		//es decir que una expresion se tenga como hijo a si mismo.
		prevExprCopy := expr.Copy()
		expr = ast.NewBynaryExpr(operator, &prevExprCopy, &r, ast.TermExpr)
	}
	return expr
}

func (p *parser) factor() ast.Expr {
	expr := p.exponential()
	for p.match(token.Slash, token.Star, token.Mod) {
		operator := p.previous()
		right := p.exponential()
		prevExprCopy := expr.Copy()
		expr = ast.NewBynaryExpr(operator, &prevExprCopy, &right, ast.FactorExpr)
	}
	return expr
}

// esto es para expresiones de la forma a^b, donde a y b son expresiones
func (p *parser) exponential() ast.Expr {
	expr := p.unary()
	for p.match(token.Hat) {
		hat := p.previous() //este ha de ser el hat ^
		//esto hace que la operacion sea asociativa hacia la derecha
		//osea que 2^2^2 = 2^(2^2)
		exponet := p.exponential()
		base := expr.Copy()
		expr = ast.NewBynaryExpr(hat, &base, &exponet, ast.ExponetialExpr)
	}
	return expr
}

func (p *parser) unary() ast.Expr {
	if p.match(token.Not, token.Minus) {
		operator := p.previous()
		right := p.unary() //esto es lo que determina la asociatividad a la derecha; !!true = !(!true)
		return ast.NewUnaryExpr(operator, &right)
	}
	return p.primary()
}

func (p *parser) primary() ast.Expr {
	if p.match(token.False) {
		return ast.NewPrymaryExpr(false)
	}

	if p.match(token.True) {
		return ast.NewPrymaryExpr(true)
	}

	if p.match(token.Nil) {
		return ast.NewPrymaryExpr(nil)
	}

	if p.match(token.Number, token.String) {
		return ast.NewPrymaryExpr(p.previous().Literal)
	}

	if p.match(token.Identifier) {
		prev := p.previous()
		return ast.NewVarExpr(&prev)
	}

	if p.match(token.LeftParen) {
		innerExpr := p.expression()
		expr := ast.NewGroupExpr(&innerExpr)
		p.consume(token.RightParen, "se esepra ')' al final de la exprecion grupal")
		return expr
	}

	p.err = UnknowPrymaryTypeErr
	//como antes de esto se asigno el error es valido retornar una Expression vacia.
	//however, si esto pasara del parser al llegar al interpreter tambien se romperia
	//ya que no reconoceria el tipo de expression.
	return ast.Expr{}
}

func (p *parser) consume(tokenType token.TokenType, message string) token.Token {
	if p.check(tokenType) {
		return p.advance()
	}
	p.err = errors.New(message)
	return token.Token{}
}

func (p *parser) match(types ...token.TokenType) bool {
	for _, tokenType := range types {
		if p.check(tokenType) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *parser) check(tokenType token.TokenType) bool {
	if p.isAtEnd() {
		return false
	}
	return p.peek().Type == tokenType
}

func (p *parser) advance() token.Token {
	if !p.isAtEnd() {
		p.current++
	}
	return p.previous()
}

func (p *parser) isAtEnd() bool {
	return p.peek().Type == token.EOF
}

func (p *parser) peek() token.Token {
	return p.tokens[p.current]
}

func (p *parser) previous() token.Token {
	return p.tokens[p.current-1]
}

// func (p *parser) peekNext() token.Token {
// 	return p.tokens[p.current+1]
// }

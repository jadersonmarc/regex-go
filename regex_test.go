package main

import "testing"

func TestParseLiteral(t *testing.T) {
	ctx := parse("a")
	if len(ctx.tokens) != 1 {
		t.Errorf("Expected 1 token, got %d", len(ctx.tokens))
	}
	if ctx.tokens[0].tokenType != literal {
		t.Errorf("Expected literal token")
	}
}

func TestMatchLiteral(t *testing.T) {
	ctx := parse("a")
	nfa := toNfa(ctx)
	if !nfa.check("a", 0) {
		t.Errorf("Expected match for 'a'")
	}
	if nfa.check("b", 0) {
		t.Errorf("Did not expect match for 'b'")
	}
}

func TestMatchStar(t *testing.T) {
	ctx := parse("a*")
	nfa := toNfa(ctx)
	if !nfa.check("", 0) {
		t.Errorf("Expected match for empty string")
	}
	if !nfa.check("a", 0) {
		t.Errorf("Expected match for 'a'")
	}
	if !nfa.check("aaa", 0) {
		t.Errorf("Expected match for 'aaa'")
	}
}

func TestMatchOr(t *testing.T) {
	ctx := parse("a|b")
	nfa := toNfa(ctx)
	if !nfa.check("a", 0) {
		t.Errorf("Expected match for 'a'")
	}
	if !nfa.check("b", 0) {
		t.Errorf("Expected match for 'b'")
	}
	if nfa.check("c", 0) {
		t.Errorf("Did not expect match for 'c'")
	}
}

func TestMatchBracket(t *testing.T) {
	ctx := parse("[abc]")
	nfa := toNfa(ctx)
	if !nfa.check("a", 0) {
		t.Errorf("Expected match for 'a'")
	}
	if !nfa.check("b", 0) {
		t.Errorf("Expected match for 'b'")
	}
	if !nfa.check("c", 0) {
		t.Errorf("Expected match for 'c'")
	}
	if nfa.check("d", 0) {
		t.Errorf("Did not expect match for 'd'")
	}
}

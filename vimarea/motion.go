package vimarea

import "unicode"

type motionKind int

const (
	motionCharExclusive motionKind = iota
	motionCharInclusive
	motionLinewise
)

type motionResult struct {
	target          pos
	kind            motionKind
	ok              bool
	preserveDesired bool
}

type findSpec struct {
	kind rune
	ch   rune
}

func (f findSpec) isForward() bool {
	if f.kind == 'f' {
		return true
	}
	return f.kind == 't'
}

func (f findSpec) isSet() bool {
	return f.kind != 0
}

func (f findSpec) reversed() findSpec {
	switch f.kind {
	case 'f':
		return findSpec{kind: 'F', ch: f.ch}
	case 'F':
		return findSpec{kind: 'f', ch: f.ch}
	case 't':
		return findSpec{kind: 'T', ch: f.ch}
	case 'T':
		return findSpec{kind: 't', ch: f.ch}
	default:
		return f
	}
}

type charClass int

const (
	classSpace charClass = iota
	classWord
	classPunct
)

func classifyRune(r rune, bigWord bool) charClass {
	if unicode.IsSpace(r) {
		return classSpace
	}
	if bigWord {
		return classWord
	}
	if isKeywordRune(r) {
		return classWord
	}
	return classPunct
}

func isKeywordRune(r rune) bool {
	if unicode.IsLetter(r) {
		return true
	}
	if unicode.IsDigit(r) {
		return true
	}
	return r == '_'
}

func firstNonBlankCol(line []rune) int {
	for i, r := range line {
		if !unicode.IsSpace(r) {
			return i
		}
	}
	return 0
}

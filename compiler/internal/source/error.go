package source

import "fmt"

// Pos ist eine Stelle im Quelltext. Line und Col sind 1-basiert; Col zählt
// Zeichen (UTF-8-Codepoints), nicht Bytes. 0 bedeutet „unbekannt“.
type Pos struct {
	File      string
	Line, Col int
}

// String formatiert die Stelle wie Turbo Pascal: "datei.pas(zeile,spalte)".
func (p Pos) String() string {
	switch {
	case p.Line > 0 && p.Col > 0:
		return fmt.Sprintf("%s(%d,%d)", p.File, p.Line, p.Col)
	case p.Line > 0:
		return fmt.Sprintf("%s(%d)", p.File, p.Line)
	default:
		return p.File
	}
}

// Fehlernummern. Sie folgen der Nummerierung von Turbo Pascal; Nummern ab 900
// sind eigene Fehler von TPWA ohne Entsprechung in TP.
//
// Welche Nummer wann gilt, ist mit TP 7.0 gemessen (Etappe 49): die Fälle
// stehen in testdata/etappe49/tp70_fehler.tsv, die bewussten Ausnahmen in
// fehlercodes_test.go.
const (
	ErrIdentExpected      = 2
	ErrSyntax             = 5
	ErrRealConst          = 6
	ErrIntConst           = 7
	ErrStringExceedsLine  = 8
	ErrTooManyNestedFiles = 9
	ErrUnexpectedEOF      = 10
	ErrInvalidFileName    = 14
	ErrFileNotFound       = 15
	ErrInvalidDirective   = 17
	ErrMisplacedCond      = 128
	ErrEndifMissing       = 129
	ErrTypeIdentExpected  = 12
	ErrInType             = 21
	ErrBeginExpected      = 36
	ErrEndExpected        = 37
	ErrInExpression       = 42
	ErrDoExpected         = 50
	ErrOfExpected         = 54
	ErrInterfaceExpected  = 55
	ErrThenExpected       = 57
	ErrToDowntoExpected   = 58
	ErrImplExpected       = 73
	ErrCircularUnit       = 68
	ErrUnitNameMismatch   = 69
	ErrUnitExpected       = 84
	ErrConstOutOfRange    = 76
	ErrSemicolonExpected  = 85
	ErrColonExpected      = 86
	ErrCommaExpected      = 87
	ErrLParenExpected     = 88
	ErrRParenExpected     = 89
	ErrEqExpected         = 90
	ErrAssignExpected     = 91
	ErrLBrackExpected     = 92
	ErrRBrackExpected     = 93
	ErrDotExpected        = 94
	ErrDotDotExpected     = 95
	ErrInStatement        = 113

	// Typprüfung
	ErrUnknownIdent        = 3
	ErrDuplicateIdent      = 4
	ErrUndefinedPtrType    = 19
	ErrVarIdentExpected    = 20
	ErrStructTooLarge      = 22
	ErrDataTooLarge        = 49
	ErrSetBaseRange        = 23
	ErrFileComponent       = 24
	ErrInvalidStringLen    = 25
	ErrTypeMismatch        = 26
	ErrInvalidSubrangeBase = 27
	ErrLowerGtUpper        = 28
	ErrOrdinalTypeExpected = 29
	ErrIntConstExpected    = 30
	ErrPointerTypeExpected = 33
	ErrInvalidResultType   = 34
	ErrIntExprExpected     = 38
	ErrOrdinalExprExpected = 39
	ErrBoolExprExpected    = 40
	ErrOperandTypes        = 41
	ErrIllegalAssignment   = 43
	ErrFieldIdentExpected  = 44
	ErrUndefinedForward    = 59
	ErrInvalidTypecast     = 61
	ErrDivisionByZero      = 62
	ErrInvalidFileType     = 63
	ErrCannotReadWrite     = 64
	ErrPointerVarExpected  = 65
	ErrStringVarExpected   = 66
	ErrStringExprExpected  = 67
	ErrCaseConstType       = 74
	ErrRecordVarExpected   = 75
	ErrFileVarExpected     = 77
	ErrPointerExprExpected = 78
	ErrNumExprExpected     = 79
	ErrLabelNotInBlock     = 80
	ErrLabelDefined        = 81
	ErrUndefinedLabel      = 82
	ErrInvalidAt           = 83
	ErrInvalidForVar       = 97
	ErrIntVarExpected      = 98
	ErrFileNotAllowed      = 99
	ErrStringLenMismatch   = 100
	ErrFieldOrder          = 101
	ErrStringConstExpected = 102
	ErrNumVarExpected      = 103
	ErrOrdinalVarExpected  = 104
	ErrCharExprExpected    = 106
	ErrNoEnclosingLoop     = 109
	ErrNoInherited         = 119
	ErrInvalidQualifier    = 121
	ErrInvalidVarRef       = 122
	ErrFilesMustBeVar      = 126
	ErrHeaderMismatch      = 131
	ErrCannotEvaluate      = 133
	ErrLabelExpected       = 35
	ErrInvalidFormat       = 135
	ErrProcVarExpected     = 142
	ErrInvalidProcRef      = 143
	// Objekte (Etappe 22), Nummern wie TP 5.5/6.0
	ErrObjectTypeExpected  = 147
	ErrLocalObjectType     = 148
	ErrVirtualExpected     = 149
	ErrMethodExpected      = 150
	ErrVirtualConstructor  = 151
	ErrConstructorExpected = 152
	ErrDestructorExpected  = 153
	ErrFailOutside         = 154

	ErrInvalidUTF8       = 900
	ErrNonASCII          = 901
	ErrNotSupported      = 902
	ErrNestingTooDeep    = 904
	ErrSourceTooLarge    = 905
	ErrProgramTooLarge   = 906
	ErrInvalidStringChar = 907
	ErrBidiChar          = 908
	ErrExternalType      = 909
	ErrExternalConflict  = 910
	ErrOneVarInit        = 911
	ErrReduceVisibility  = 912
	// 903 (bis Etappe 48: Break außerhalb einer Schleife, jetzt 109) und 913
	// (Konstruktor fehlt) werden nicht neu vergeben
	ErrInvalidResource   = 914
	ErrDuplicateResource = 915
	ErrSwitchConflict    = 917
)

var messages = map[int]string{
	ErrIdentExpected:     "Identifier expected",
	ErrTypeIdentExpected: "Type identifier expected",
	ErrInType:            "Error in type",
	ErrBeginExpected:     "BEGIN expected",
	ErrEndExpected:       "END expected",
	ErrInExpression:      "Error in expression",
	ErrDoExpected:        "DO expected",
	ErrOfExpected:        "OF expected",
	ErrInterfaceExpected: "INTERFACE expected",
	ErrThenExpected:      "THEN expected",
	ErrToDowntoExpected:  "TO or DOWNTO expected",
	ErrImplExpected:      "IMPLEMENTATION expected",
	ErrCircularUnit:      "Circular unit reference",
	ErrUnitNameMismatch:  "Unit name mismatch",
	ErrUnitExpected:      "UNIT expected",
	ErrSemicolonExpected: `";" expected`,
	ErrColonExpected:     `":" expected`,
	ErrCommaExpected:     `"," expected`,
	ErrLParenExpected:    `"(" expected`,
	ErrRParenExpected:    `")" expected`,
	ErrEqExpected:        `"=" expected`,
	ErrAssignExpected:    `":=" expected`,
	ErrLBrackExpected:    `"[" or "(." expected`,
	ErrRBrackExpected:    `"]" or ".)" expected`,
	ErrDotExpected:       `"." expected`,
	ErrDotDotExpected:    `".." expected`,
	ErrInStatement:       "Error in statement",
	ErrNotSupported:      "Not supported by TPWA",

	ErrUnknownIdent:        "Unknown identifier",
	ErrDuplicateIdent:      "Duplicate identifier",
	ErrUndefinedPtrType:    "Undefined type in pointer definition",
	ErrVarIdentExpected:    "Variable identifier expected",
	ErrStructTooLarge:      "Structure too large",
	ErrDataTooLarge:        "Data segment too large",
	ErrSetBaseRange:        "Set base type out of range",
	ErrFileComponent:       "File components may not be files or objects",
	ErrInvalidStringLen:    "Invalid string length",
	ErrTypeMismatch:        "Type mismatch",
	ErrInvalidSubrangeBase: "Invalid subrange base type",
	ErrLowerGtUpper:        "Lower bound greater than upper bound",
	ErrOrdinalTypeExpected: "Ordinal type expected",
	ErrIntConstExpected:    "Integer constant expected",
	ErrPointerTypeExpected: "Pointer type identifier expected",
	ErrInvalidResultType:   "Invalid function result type",
	ErrIntExprExpected:     "Integer expression expected",
	ErrOrdinalExprExpected: "Ordinal expression expected",
	ErrBoolExprExpected:    "Boolean expression expected",
	ErrOperandTypes:        "Operand types do not match operator",
	ErrIllegalAssignment:   "Illegal assignment",
	ErrFieldIdentExpected:  "Field identifier expected",
	ErrUndefinedForward:    "Undefined forward",
	ErrInvalidTypecast:     "Invalid type cast",
	ErrDivisionByZero:      "Division by zero",
	ErrInvalidFileType:     "Invalid file type",
	ErrCannotReadWrite:     "Cannot Read or Write variables of this type",
	ErrPointerVarExpected:  "Pointer variable expected",
	ErrStringVarExpected:   "String variable expected",
	ErrStringExprExpected:  "String expression expected",
	ErrCaseConstType:       "Constant and CASE types do not match",
	ErrRecordVarExpected:   "Record or object variable expected",
	ErrFileVarExpected:     "File variable expected",
	ErrPointerExprExpected: "Pointer expression expected",
	ErrFileNotAllowed:      "File types are not allowed here",
	ErrStringLenMismatch:   "String length mismatch",
	ErrFieldOrder:          "Invalid ordering of fields",
	ErrStringConstExpected: "String constant expected",
	ErrNumVarExpected:      "Integer or real variable expected",
	ErrCharExprExpected:    "Character expression expected",
	ErrNoEnclosingLoop:     "No enclosing FOR, WHILE, or REPEAT statement",
	ErrNoInherited:         "No inherited methods are accessible here",
	ErrCannotEvaluate:      "Cannot evaluate this expression",
	ErrMisplacedCond:       "Misplaced conditional directive",
	ErrEndifMissing:        "ENDIF directive missing",
	ErrNumExprExpected:     "Integer or real expression expected",
	ErrLabelNotInBlock:     "Label not within current block",
	ErrLabelExpected:       "Label identifier expected",
	ErrLabelDefined:        "Label already defined",
	ErrUndefinedLabel:      "Undefined label in preceding statement part",
	ErrInvalidAt:           "Invalid @ argument",
	ErrInvalidForVar:       "Invalid FOR control variable",
	ErrIntVarExpected:      "Integer variable expected",
	ErrOrdinalVarExpected:  "Ordinal variable expected",
	ErrInvalidQualifier:    "Invalid qualifier",
	ErrInvalidVarRef:       "Invalid variable reference",
	ErrFilesMustBeVar:      "Files must be var parameters",
	ErrHeaderMismatch:      "Header does not match previous definition",
	ErrInvalidFormat:       "Invalid format specifier",
	ErrProcVarExpected:     "Pointer or procedural variable expected",
	ErrInvalidProcRef:      "Invalid procedure or function reference",
	ErrObjectTypeExpected:  "Object type expected",
	ErrLocalObjectType:     "Local object types are not allowed",
	ErrVirtualExpected:     "VIRTUAL expected",
	ErrMethodExpected:      "Method identifier expected",
	ErrVirtualConstructor:  "Virtual constructors are not allowed",
	ErrConstructorExpected: "Constructor identifier expected",
	ErrDestructorExpected:  "Destructor identifier expected",
	ErrFailOutside:         "Fail only allowed within constructors",
	ErrReduceVisibility:    "Cannot reduce visibility of virtual method",
	ErrInvalidResource:     "Invalid resource file",
	ErrDuplicateResource:   "Duplicate resource",
	ErrSwitchConflict:      "Switch conflict",
	ErrSyntax:              "Syntax error",
	ErrRealConst:           "Error in real constant",
	ErrIntConst:            "Error in integer constant",
	ErrStringExceedsLine:   "String constant exceeds line",
	ErrTooManyNestedFiles:  "Too many nested files",
	ErrSourceTooLarge:      "Source too large",
	ErrNestingTooDeep:      "Nesting too deep",
	ErrProgramTooLarge:     "Program too large",
	ErrInvalidStringChar:   "Invalid character in string literal",
	ErrBidiChar:            "Bidirectional control character",
	ErrExternalType:        "Type not allowed in external or exported routine",
	ErrExternalConflict:    "Conflicting external declaration",
	ErrOneVarInit:          "Only one variable can be initialized",
	ErrUnexpectedEOF:       "Unexpected end of file",
	ErrInvalidFileName:     "Invalid file name",
	ErrFileNotFound:        "File not found",
	ErrInvalidDirective:    "Invalid compiler directive",
	ErrConstOutOfRange:     "Constant out of range",
	ErrInvalidUTF8:         "Source file is not valid UTF-8; convert it with: iconv -f CP437 -t UTF-8",
	ErrNonASCII:            "Invalid character; identifiers and symbols must be ASCII",
}

// Error ist ein Compilerfehler mit Position und TP-Fehlernummer.
type Error struct {
	Pos  Pos
	Code int
	Msg  string
}

// Errorf erzeugt einen Fehler mit dem Standardtext zu code; detail wird, falls
// nicht leer, in Klammern angehängt.
func Errorf(pos Pos, code int, detail string, args ...any) *Error {
	msg := messages[code]
	if msg == "" {
		msg = fmt.Sprintf("Error %d", code)
	}
	if detail != "" {
		msg += " (" + fmt.Sprintf(detail, args...) + ")"
	}
	return &Error{Pos: pos, Code: code, Msg: msg}
}

// Error formatiert wie Turbo Pascal: "datei.pas(zeile,spalte): Error NN: Text".
func (e *Error) Error() string {
	return fmt.Sprintf("%s: Error %d: %s", e.Pos, e.Code, e.Msg)
}

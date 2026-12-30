package diff

import (
	"strings"
	"testing"
)

func TestSplitStatements(t *testing.T) {
	content := `
-- comment line
# another comment
/* block comment ; */
CREATE TABLE t (
  id INT NOT NULL,
  name VARCHAR(20) DEFAULT 'a;b'
);
INSERT INTO t VALUES (1, 'x');
`
	stmts := splitStatements(content)
	if len(stmts) != 2 {
		t.Fatalf("expected 2 statements, got %d: %#v", len(stmts), stmts)
	}
	if !strings.Contains(stmts[0], "CREATE TABLE t") || !strings.Contains(stmts[0], "'a;b'") {
		t.Fatalf("unexpected first statement: %q", stmts[0])
	}
	if stmts[1] != "INSERT INTO t VALUES (1, 'x')" {
		t.Fatalf("unexpected second statement: %q", stmts[1])
	}
	if got := splitStatements("\n-- only comment\n# x\n   \n"); len(got) != 0 {
		t.Fatalf("expected no statements, got %#v", got)
	}
}

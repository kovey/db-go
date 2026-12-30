package diff

import (
	"context"
	"os"
	"strings"

	"github.com/kovey/db-go/ksql/dir"
	ksql "github.com/kovey/db-go/v3"
	"github.com/kovey/db-go/v3/sql"
	"github.com/kovey/debug-go/debug"
)

func Migrate(driverName, dsn, dbname, path string) error {
	conn, err := getConn(driverName, dsn)
	if err != nil {
		return err
	}
	if conn.Database() != nil {
		defer conn.Database().Close()
	}
	return migrateWithConn(conn, dbname, path)
}

func migrateWithConn(conn ksql.ConnectionInterface, dbname, path string) error {
	files, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	debug.Info("migrate from [%s] to [%s] begin...", path, dbname)
	defer debug.Info("migrate from [%s] to [%s] end.", path, dbname)
	ctx := context.Background()
	if err := conn.Begin(ctx, nil); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = conn.Rollback(ctx)
		}
	}()

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		content, err := os.ReadFile(path + dir.Sep() + file.Name())
		if err != nil {
			return err
		}
		debug.Info("migrate file[%s%s%s] begin...", path, dir.Sep(), file.Name())
		for _, stmt := range splitStatements(string(content)) {
			if _, err := conn.ExecRaw(ctx, sql.Raw(stmt)); err != nil {
				return err
			}
		}
		debug.Info("migrate file[%s%s%s] end.", path, dir.Sep(), file.Name())
	}

	if err := conn.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

func splitStatements(content string) []string {
	scanner := &sqlScanner{content: content, state: 'n'}
	scanner.scan()
	return scanner.statements
}

type sqlScanner struct {
	content    string
	current    strings.Builder
	statements []string
	state      byte
}

func (s *sqlScanner) scan() {
	for i := 0; i < len(s.content); i++ {
		switch s.state {
		case 'n':
			i = s.scanNormal(i)
		case '\'':
			i = s.scanSingle(i)
		case '"':
			i = s.scanDouble(i)
		case '`':
			i = s.scanBacktick(i)
		case 'l':
			if s.content[i] == '\n' {
				s.state = 'n'
				s.current.WriteByte('\n')
			}
		case 'b':
			i = s.scanBlockComment(i)
		}
	}
	s.flush()
}

func (s *sqlScanner) flush() {
	stmt := strings.TrimSpace(s.current.String())
	if stmt != "" {
		s.statements = append(s.statements, stmt)
	}
	s.current.Reset()
}

func (s *sqlScanner) scanNormal(i int) int {
	c := s.content[i]
	switch c {
	case '\'', '"', '`':
		s.state = c
		s.current.WriteByte(c)
	case '#':
		s.state = 'l'
	case '-':
		if s.isLineCommentStart(i) {
			s.state = 'l'
			return i + 1
		}
		s.current.WriteByte(c)
	case '/':
		if i+1 < len(s.content) && s.content[i+1] == '*' {
			s.state = 'b'
			return i + 1
		}
		s.current.WriteByte(c)
	case ';':
		s.flush()
	default:
		s.current.WriteByte(c)
	}
	return i
}

func (s *sqlScanner) isLineCommentStart(i int) bool {
	if i+1 >= len(s.content) || s.content[i+1] != '-' {
		return false
	}
	if i+2 >= len(s.content) {
		return true
	}
	next := s.content[i+2]
	return next == ' ' || next == '\t' || next == '\n' || next == '\r'
}

func (s *sqlScanner) scanSingle(i int) int {
	c := s.content[i]
	s.current.WriteByte(c)
	if c == '\\' && i+1 < len(s.content) {
		s.current.WriteByte(s.content[i+1])
		return i + 1
	}
	if c != '\'' {
		return i
	}
	if i+1 < len(s.content) && s.content[i+1] == '\'' {
		s.current.WriteByte('\'')
		return i + 1
	}
	s.state = 'n'
	return i
}

func (s *sqlScanner) scanDouble(i int) int {
	c := s.content[i]
	s.current.WriteByte(c)
	if c == '\\' && i+1 < len(s.content) {
		s.current.WriteByte(s.content[i+1])
		return i + 1
	}
	if c == '"' {
		s.state = 'n'
	}
	return i
}

func (s *sqlScanner) scanBacktick(i int) int {
	c := s.content[i]
	s.current.WriteByte(c)
	if c != '`' {
		return i
	}
	if i+1 < len(s.content) && s.content[i+1] == '`' {
		s.current.WriteByte('`')
		return i + 1
	}
	s.state = 'n'
	return i
}

func (s *sqlScanner) scanBlockComment(i int) int {
	if s.content[i] == '*' && i+1 < len(s.content) && s.content[i+1] == '/' {
		s.state = 'n'
		return i + 1
	}
	return i
}

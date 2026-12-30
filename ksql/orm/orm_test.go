package orm

import (
	"strings"
	"testing"

	"github.com/kovey/db-go/ksql/schema"
)

type fakeColumn struct {
	name     string
	typ      string
	nullable bool
	comment  string
	key      string
}

func (c *fakeColumn) Name() string                               { return c.name }
func (c *fakeColumn) Default() string                            { return "" }
func (c *fakeColumn) Nullable() bool                             { return c.nullable }
func (c *fakeColumn) Type() string                               { return c.typ }
func (c *fakeColumn) Length() int                                { return 0 }
func (c *fakeColumn) NumLen() int                                { return 0 }
func (c *fakeColumn) Scale() int                                 { return 0 }
func (c *fakeColumn) DateTimeLen() int                           { return 0 }
func (c *fakeColumn) Comment() string                            { return c.comment }
func (c *fakeColumn) Extra() string                              { return "" }
func (c *fakeColumn) HasChanged(schema.ColumnInfoInterface) bool { return false }
func (c *fakeColumn) HasDefault() bool                           { return false }
func (c *fakeColumn) AutoIncrement() bool                        { return false }
func (c *fakeColumn) Key() string                                { return c.key }

type fakeTable struct {
	name    string
	columns []schema.ColumnInfoInterface
}

func (t *fakeTable) Name() string                              { return t.name }
func (t *fakeTable) Charset() string                           { return "utf8mb4" }
func (t *fakeTable) Collation() string                         { return "utf8mb4_general_ci" }
func (t *fakeTable) Comment() string                           { return "table comment" }
func (t *fakeTable) Engine() string                            { return "InnoDB" }
func (t *fakeTable) Fields() []schema.ColumnInfoInterface      { return t.columns }
func (t *fakeTable) HasChanged(schema.TableInfoInterface) bool { return false }
func (t *fakeTable) HasColumn(schema.ColumnInfoInterface) bool { return false }
func (t *fakeTable) Indexes() []schema.IndexInfoInterface      { return nil }
func (t *fakeTable) HasIndex(schema.IndexInfoInterface) bool   { return false }
func (t *fakeTable) GetIndex(string) schema.IndexInfoInterface { return nil }
func (t *fakeTable) CheckChanges(schema.TableInfoInterface) schema.ChangedInterface {
	return nil
}
func (t *fakeTable) GetColumn(string) schema.ColumnInfoInterface { return nil }

func TestBuildModelTplDedupesTimeImportAndFormats(t *testing.T) {
	table := &fakeTable{name: "user", columns: []schema.ColumnInfoInterface{
		&fakeColumn{name: "id", typ: "bigint", key: "PRI"},
		&fakeColumn{name: "create_time", typ: "datetime", nullable: true},
		&fakeColumn{name: "update_time", typ: "datetime"},
		&fakeColumn{name: "name", typ: "varchar", nullable: true},
	}}
	tpl, err := buildModelTpl(table, "models", "dbname", "CREATE TABLE `user` (`id` int)")
	if err != nil {
		t.Fatalf("buildModelTpl error: %v", err)
	}
	code, err := tpl.Parse()
	if err != nil {
		t.Fatalf("format generated code error: %v", err)
	}
	text := string(code)
	if strings.Count(text, `"time"`) != 1 {
		t.Fatalf("expected time import once, got: %s", text)
	}
	normalized := strings.Join(strings.Fields(text), " ")
	for _, want := range []string{`Table_User = "user"`, "CreateTime *time.Time", "model.Type_Int"} {
		if !strings.Contains(normalized, want) {
			t.Fatalf("generated code missing %q:\n%s", want, text)
		}
	}
}

func TestBuildModelTplWithoutPrimaryKeyReturnsError(t *testing.T) {
	table := &fakeTable{name: "no_pk", columns: []schema.ColumnInfoInterface{
		&fakeColumn{name: "name", typ: "varchar"},
	}}
	_, err := buildModelTpl(table, "models", "dbname", "CREATE TABLE `no_pk` (`name` varchar(20))")
	if err == nil || !strings.Contains(err.Error(), "no primary key") {
		t.Fatalf("expected no primary key error, got %v", err)
	}
}

func TestBuildModelTplCompositePrimaryKeyGeneratesValidCode(t *testing.T) {
	table := &fakeTable{name: "user_role", columns: []schema.ColumnInfoInterface{
		&fakeColumn{name: "user_id", typ: "bigint", key: "PRI"},
		&fakeColumn{name: "role_id", typ: "bigint", key: "PRI"},
	}}
	tpl, err := buildModelTpl(table, "models", "dbname", "CREATE TABLE `user_role` (`user_id` bigint, `role_id` bigint)")
	if err != nil {
		t.Fatalf("buildModelTpl error: %v", err)
	}
	code, err := tpl.Parse()
	if err != nil {
		t.Fatalf("format generated code error: %v", err)
	}
	text := string(code)
	normalized := strings.Join(strings.Fields(text), " ")
	for _, want := range []string{`Table_UserRole = "user_role"`, "Table_UserRole_UserId, model.Type_Int", "UserId int64", "RoleId int64"} {
		if !strings.Contains(normalized, want) {
			t.Fatalf("generated code missing %q:\n%s", want, text)
		}
	}
}

func TestGetTypeMapping(t *testing.T) {
	cases := map[string]string{
		"char":         "string",
		"longtext":     "string",
		"bigint":       "int64",
		"enum":         "int16",
		"unknown_type": "string",
	}
	for typ, want := range cases {
		if got := getType(typ); got != want {
			t.Fatalf("getType(%s)=%s, want %s", typ, got, want)
		}
	}
}

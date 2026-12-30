package compile

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"
)

const (
	korm_gen_flag      = "//go:korm "
	korm_gen_flag_only = "//go:korm"
	method_query       = "Query"
	method_save        = "Save"
	method_delete      = "Delete"
	method_columns     = "Columns"
	method_values      = "Values"
	method_clone       = "Clone"
	struct_model       = "Model"
)

var support_methods = map[string]byte{
	method_query:   1,
	method_save:    1,
	method_delete:  1,
	method_columns: 1,
	method_values:  1,
	method_clone:   1,
}

func isSupport(fnName string) bool {
	_, ok := support_methods[fnName]
	return ok
}

func getMethod(method string) string {
	method = strings.ToLower(method)
	for m := range support_methods {
		if method == strings.ToLower(m) {
			return m
		}
	}

	return ""
}

func isKormStruct(gn *ast.GenDecl, flag *string) bool {
	for i := len(gn.Doc.List) - 1; i >= 0; i-- {
		if strings.HasPrefix(strings.Trim(gn.Doc.List[i].Text, " "), korm_gen_flag) {
			*flag = strings.ReplaceAll(gn.Doc.List[i].Text, korm_gen_flag, "")
			return true
		}

		if strings.Trim(gn.Doc.List[i].Text, " ") == korm_gen_flag_only {
			return true
		}
	}

	return false
}

func _parseStruct(pkg *_packageFile) *_structInfos {
	sts := newStructInfos()
	for file, f := range pkg.files {
		for _, d := range f.Decls {
			if gn, ok := d.(*ast.GenDecl); ok && gn.Doc != nil {
				parseGenDecl(sts, file, f, gn)
			}

			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil {
				parseFuncDecl(sts, file, f, fn)
			}
		}
	}

	return sts
}

func parseGenDecl(sts *_structInfos, file string, f *ast.File, gn *ast.GenDecl) {
	var flag string
	if !isKormStruct(gn, &flag) {
		return
	}

	st := findOrCreateStruct(sts, file, f, gn)
	if st == nil {
		return
	}
	if flag != "" {
		st.hasGen = true
		st.flag = flag
		sts.files[file] = f
	}
	sts.structs[st.name] = st
}

func findOrCreateStruct(sts *_structInfos, file string, f *ast.File, gn *ast.GenDecl) *_structInfo {
	for _, s := range gn.Specs {
		ss, ok := s.(*ast.TypeSpec)
		if !ok {
			continue
		}
		if tmp, ok := sts.structs[ss.Name.Name]; ok {
			tmp.ts = ss
			return tmp
		}
		st := &_structInfo{name: ss.Name.Name, file: f, filePath: file, tpl: &templateKorm{Name: ss.Name.Name}, ts: ss, fns: make(map[string]*_funcInfo)}
		sts.structs[st.name] = st
		return st
	}
	return nil
}

func parseFuncDecl(sts *_structInfos, file string, f *ast.File, fn *ast.FuncDecl) {
	receiver := funcReceiver(fn)
	if receiver == "" || !isSupport(fn.Name.Name) {
		return
	}
	has := hasKormGenDoc(fn)
	st := sts.structs[receiver]
	if st == nil {
		st = &_structInfo{name: receiver, filePath: file, file: f, tpl: &templateKorm{Name: receiver}, fnHasGen: has, fns: make(map[string]*_funcInfo)}
		sts.structs[receiver] = st
	}
	ffn := &_funcInfo{fn: fn, hasGen: has, structName: "self"}
	if len(fn.Recv.List[0].Names) > 0 {
		ffn.recvName = fn.Recv.List[0].Names[0].Name
	}
	st.fns[fn.Name.Name] = ffn
	if has {
		st.fnHasGen = true
		if _, ok := sts.files[file]; !ok {
			sts.files[file] = f
		}
	}
}

func funcReceiver(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	star, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
	if !ok || star.X == nil {
		return ""
	}
	ident, ok := star.X.(*ast.Ident)
	if !ok {
		return ""
	}
	return ident.Name
}

func hasKormGenDoc(fn *ast.FuncDecl) bool {
	if fn.Doc == nil {
		return false
	}
	for i := len(fn.Doc.List) - 1; i >= 0; i-- {
		if strings.Trim(fn.Doc.List[i].Text, " ") == korm_gen_flag_only {
			return true
		}
	}
	return false
}

func Compile(projectDir, tempDir string, args []string) error {
	packageInfo, err := parsePackageInfo(projectDir, "")
	if err != nil {
		return err
	}
	if packageInfo.Module.Path == "" {
		return fmt.Errorf("module in %s not found", projectDir)
	}
	files := make([]string, 0, len(args))
	projectName := packageInfo.Module.Path
	packageName := packageInfo.Name
	for i, arg := range args {
		if arg == "-p" && i+1 < len(args) {
			packageName = args[i+1]
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if strings.HasPrefix(arg, projectDir+string(filepath.Separator)) && strings.HasSuffix(arg, ".go") {
			files = append(files, arg)
		}
	}

	if (packageName != "main" && !strings.HasPrefix(packageName, projectName)) || len(files) == 0 {
		return nil
	}

	fset := token.NewFileSet()
	pkg := newPackageFile(projectDir, packageInfo.Name)
	if err := pkg.ParseFile(fset, files); err != nil {
		return err
	}

	sts := _parseStruct(pkg)
	return sts.replace(fset, tempDir, args)
}

package serv

import (
	"fmt"
	"github.com/kovey/cli-go/app"
	"github.com/kovey/db-go/ksql/dir"
	"github.com/kovey/db-go/ksql/orm"
	"github.com/kovey/db-go/ksql/version"
	"github.com/kovey/debug-go/debug"
	"os"
	"os/exec"
	"strings"
)

func (s *serv) orm(a app.AppInterface) error {
	fromDsn := ""
	if from, _ := a.Get("orm", "from"); from.IsInput() {
		fromDsn = from.String()
	} else {
		fromDsn = s.getFromDsn()
	}
	dirVal := ""
	if dir, _ := a.Get("orm", "dir"); dir.IsInput() {
		dirVal = dir.String()
	} else {
		dirVal = os.Getenv("MODELS_PATH")
		if dirVal == "" {
			return fmt.Errorf("dir is empty")
		}
	}

	driverName := ""
	if d, _ := a.Get("orm", "driver"); d.IsInput() {
		driverName = d.String()
	} else {
		driverName = os.Getenv("DB_DRIVER")
	}
	dbName := ""
	if db, _ := a.Get("orm", "fromdb"); db.IsInput() {
		dbName = db.String()
	} else {
		dbName = os.Getenv("DB_NAME")
	}
	return orm.Orm(driverName, fromDsn, dirVal, dbName)
}

func (s *serv) Run(a app.AppInterface) error {
	method, err := a.Arg(0, app.TYPE_STRING)
	if err != nil {
		s.Usage()
		return nil
	}
	switch method.String() {
	case "migrate":
		return s.migrate(a)
	case "diff":
		return s.diff(a)
	case "migplug":
		return s.migplug(a)
	case "orm":
		return s.orm(a)
	case "config":
		return s.config(a)
	default:
		s.Usage()
		return nil
	}
}

func (s *serv) config(a app.AppInterface) error {
	if flag, err := a.Get("config", "c"); err == nil && flag.IsInput() {
		_, err := os.Stat(".env")
		if !os.IsNotExist(err) {
			return nil
		}

		return os.WriteFile(".env", []byte(config_tpl), 0o644)
	}

	if flag, err := a.Get("config", "e"); err == nil && flag.IsInput() {
		commands := []string{"vim", "vi", "nvim", "emacs", "gedit"}
		for _, command := range commands {
			if _, err := exec.LookPath(command); err == nil {
				cmd := exec.Command(command, ".env")
				cmd.Stdout = os.Stdout
				cmd.Stdin = os.Stdin
				return cmd.Run()
			}
		}

		return fmt.Errorf("editor not install, please install one of [%s]", strings.Join(commands, ","))
	}

	if flag, err := a.Get("config", "l"); err == nil && flag.IsInput() {
		content, err := os.ReadFile(".env")
		if err != nil {
			fmt.Println("no configs")
			return nil
		}

		fmt.Println(string(content))
		return nil
	}

	return nil
}

func (s *serv) build(a app.AppInterface) error {
	version, _ := a.Get("migplug", "build", "v")
	if !version.IsInput() {
		return fmt.Errorf("-v is empty")
	}

	dirVal := ""
	if dir, err := a.Get("migplug", "build", "dir"); err == nil && dir.IsInput() {
		dirVal = dir.String()
	} else {
		dirVal = os.Getenv("PLUGIN_MIGRATOR_PATH")
		if dirVal == "" {
			return fmt.Errorf("dir is empty")
		}
	}

	path := fmt.Sprintf("%s%s%s", dirVal, dir.Sep(), version)
	stat, err := os.Stat(path + dir.Sep() + "migrate.go")
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s migrators not created, please use `ksql migplug make -v %s -n xxx` create migrator", version, version)
		}
		return err
	}

	if stat.IsDir() {
		return fmt.Errorf("%s is not file", path)
	}

	cmd := exec.Command("go", "build", "-C", path, "-buildmode=plugin", "-o", "migrate.so", "migrate.go")
	debug.Info("%s migrator build begin, please wait...", version)
	defer debug.Info("%s migrator build end.", version)
	return cmd.Run()
}

func (s *serv) mkdir(dir string) error {
	err := os.MkdirAll(dir, 0o755)
	if err == os.ErrExist {
		return nil
	}

	return err
}

func (s *serv) Shutdown(app.AppInterface) error {
	return nil
}

func (s *serv) Version() string {
	return version.Version()
}

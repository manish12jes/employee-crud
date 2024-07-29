package component

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jinzhu/gorm"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
)

var (
	dbWrite, dbRead *gorm.DB
	dbLogger        *log.Logger
	isDebug         bool
)

type DBLogFormatter struct {
	EnableColor bool
}

func InitDB() {
	isDebug = config.GetBool("debug")
	fmt.Println(fmt.Sprintf("debug: %v", isDebug))

	if isDebug {
		log_dir := config.GetString("save_path")
		if _, err := os.Stat(log_dir); os.IsNotExist(err) {
			if err := os.Mkdir(log_dir, os.FileMode(0775)); err != nil {
				panic(err)
			}
		}

		dbLogger = log.New()
		lf := fmt.Sprintf("%sdatabase.log", log_dir)

		fmt.Println(lf)

		f, err := os.OpenFile(lf, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666)
		if err != nil {
			panic(err)
		}
		dbLogger.Formatter = &DBLogFormatter{EnableColor: false}
		dbLogger.Out = f
	}
}

func GetWriteDB() *gorm.DB {
	if dbWrite == nil {
		dbWrite = CreateDBConnection(config.GetString("database.write"))
	}
	return dbWrite
}

func GetReadDB() *gorm.DB {
	if dbRead == nil {
		dbRead = CreateDBConnection(config.GetString("database.read"))
	}
	return dbRead
}

func CreateDBConnection(descriptor string) *gorm.DB {
	db, err := gorm.Open("mysql", descriptor)
	if err != nil {
		panic(err)
	}
	if isDebug {
		db.LogMode(true)
		db.SetLogger(gorm.Logger{dbLogger})
	}
	db.DB().SetMaxIdleConns(config.GetInt("database.maxidle"))
	db.DB().SetMaxOpenConns(config.GetInt("database.maxcons"))
	return db
}

func (f *DBLogFormatter) Format(entry *log.Entry) ([]byte, error) {
	var keys []string = make([]string, 0, len(entry.Data))
	for k := range entry.Data {
		keys = append(keys, k)
	}

	b := &bytes.Buffer{}
	if entry.Message != "" {
		m := entry.Message
		if f.EnableColor == false {
			for _, v := range []string{
				"\033[33m",
				"\033[35m",
				"\033[36;1m",
				"\033[31;1m",
				"\033[0m",
			} {
				m = strings.Replace(m, v, "", -1)
			}
		}
		b.WriteString(m)
	}
	b.WriteByte('\n')
	return b.Bytes(), nil
}

func CloseDb() {
	if dbRead != nil {
		dbRead.Close()
	}
	if dbWrite != nil {
		dbWrite.Close()
	}
}

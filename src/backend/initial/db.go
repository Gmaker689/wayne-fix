package initial

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/orm"
	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"

	"github.com/Qihoo360/wayne/src/backend/database/initial"
	"github.com/Qihoo360/wayne/src/backend/util/logs"
)

const DbDriverName = "mysql"

func InitDb() {
	orm.RegisterDriver(DbDriverName, orm.DRMySQL)

	// ensure database exist
	err := ensureDatabase()
	if err != nil {
		panic(err)
	}
	db, err := orm.GetDB()
	if err != nil {
		panic(err)
	}
	ttl := beego.AppConfig.DefaultInt("DBConnTTL", 30)

	db.SetConnMaxLifetime(time.Duration(ttl) * time.Second)

	orm.Debug = beego.AppConfig.DefaultBool("ShowSql", false)
}

func ensureDatabase() error {
	needInit := false
	dbName := beego.AppConfig.String("DBName")
	dbURL := fmt.Sprintf("%s:%s@%s/", beego.AppConfig.String("DBUser"),
		beego.AppConfig.String("DBPasswd"), beego.AppConfig.String("DBTns"))

	// 等待 MySQL 就绪，最多重试 30 次（每次间隔 2 秒）
	var db *sql.DB
	var err error
	maxRetries := 30
	for i := 0; i < maxRetries; i++ {
		db, err = sql.Open(DbDriverName, fmt.Sprintf("%s%s", dbURL, dbName))
		if err == nil {
			err = db.Ping()
			if err == nil {
				// 连接成功
				break
			}
			// 如果是 "Unknown database" 错误 (1049)，说明 MySQL 已就绪但库不存在
			if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1049 {
				needInit = true
				break
			}
			db.Close()
		}
		if i < maxRetries-1 {
			logs.Info("等待 MySQL 就绪... (%d/%d)", i+1, maxRetries)
			time.Sleep(2 * time.Second)
		}
	}
	if err != nil && !needInit {
		return fmt.Errorf("连接 MySQL 失败（已重试 %d 次）: %v", maxRetries, err)
	}
	defer db.Close()

	// 数据库不存在，创建之
	if needInit {
		dbForCreateDatabase, err := sql.Open(DbDriverName, addLocation(dbURL))
		if err != nil {
			return err
		}
		defer dbForCreateDatabase.Close()
		_, err = dbForCreateDatabase.Exec(fmt.Sprintf("CREATE DATABASE %s CHARACTER SET utf8 COLLATE utf8_general_ci;", dbName))
		if err != nil {
			return err
		}
	}

	logs.Debug("Initialize database connection: %s", strings.Replace(dbURL, beego.AppConfig.String("DBPasswd"), "****", 1))

	err = orm.RegisterDataBase("default", "mysql", addLocation(fmt.Sprintf("%s%s", dbURL, dbName)))
	if err != nil {
		return err

	}
	if needInit {
		err = orm.RunSyncdb("default", false, true)
		if err != nil {
			return err
		}
		for _, insertSql := range initial.InitialData {
			_, err = orm.NewOrm().Raw(insertSql).Exec()
			if err != nil {
				return err
			}
		}

	}
	return nil
}

func addLocation(dbURL string) string {
	// https://stackoverflow.com/questions/30074492/what-is-the-difference-between-utf8mb4-and-utf8-charsets-in-mysql
	return fmt.Sprintf("%s?charset=utf8mb4&loc=%s", dbURL, beego.AppConfig.DefaultString("DBLoc", "Asia%2FShanghai"))
}

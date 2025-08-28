package logprint

import (
	"fmt"
	"time"
)

func Info(msg interface{}) {
	t := time.Now()
	fmt.Printf("[info] %s:%s \n", t.Format("2006-01-02 15:04:05.000"), msg)

} //不是大写字母开头的，就不能被调用导入。如果不想被调用，是私有的方法，将Info 那个位置改为info，

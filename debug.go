package logprint //这里包名随便起，这里起的是geovislogprint

import (
	"fmt"
	"time"
)

func Debug(msg interface{}) {
	t := time.Now()
	fmt.Printf("[debug]%s:%s\n", t.Format("2006-01-02 15-04-05.000"), msg)

}

//一个包可以有很多个方法

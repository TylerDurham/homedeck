package shared

import (
	"fmt"
	"runtime"
	"strings"
)

func FuncNameFull(target int) string {
	pc, _, _, ok := runtime.Caller(target)
	if !ok {
		fmt.Println("could not get caller")
		return ""
	}
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		fmt.Println("no function info")
		return ""
	}
	return fn.Name()
}

func FuncNameShort(target int) string {
	full := FuncNameFull(target)
	full = strings.TrimSuffix(full, "-fm")       // method values, e.g. app.Handler
	full = strings.ReplaceAll(full, "[...]", "") // generic functions

	base := full[strings.LastIndex(full, "/")+1:] // web.(*App).HTMXPostNewBookmark
	pkg, _, _ := strings.Cut(base, ".")
	name := base[strings.LastIndex(base, ".")+1:]
	return fmt.Sprintf("%s.%s", pkg, name)
}

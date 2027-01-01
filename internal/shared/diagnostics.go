// Package shared
package shared

import (
	"fmt"
	"runtime"
	"strings"
)

// FuncNameFull returns the fully-qualified name of the function that called
// FuncNameFull, resolved via runtime.Caller. The target parameter is the
// number of stack frames to skip (0 = FuncNameFull itself, 1 = its caller).
// Returns the empty string if the caller cannot be resolved; no errors are
// returned.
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

// FuncNameShort returns a shortened form of the caller's fully-qualified
// function name, e.g. "handlers.GetHealthz" instead of
// "github.com/user/project/internal/web/handlers.(*Handlers).GetHealthz".
// It strips the module path, pointer receivers, and generic type parameters.
// The target parameter is the number of stack frames to skip (0 =
// FuncNameShort itself, 1 = its caller). Returns the empty string if the
// caller cannot be resolved; no errors are returned.
func FuncNameShort(target int) string {
	full := FuncNameFull(target + 1)
	full = strings.TrimSuffix(full, "-fm")       // method values, e.g. app.Handler
	full = strings.ReplaceAll(full, "[...]", "") // generic functions

	base := full[strings.LastIndex(full, "/")+1:] // web.(*App).HTMXPostNewBookmark
	pkg, _, _ := strings.Cut(base, ".")
	name := base[strings.LastIndex(base, ".")+1:]
	return fmt.Sprintf("%s.%s", pkg, name)
}

const FuncNameAttr = "exec"

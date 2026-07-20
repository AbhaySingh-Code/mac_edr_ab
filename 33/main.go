package main

/*
#include <spawn.h>
#include <signal.h>
#include <fcntl.h>
#include <sys/wait.h>
#include <stdlib.h>
#include <string.h>
extern char **environ;
*/
import "C"
import (
	"fmt"
	"os"
	"unsafe"
)

func main() {
	// --- piece 3: posix_spawnattr_t ---
	var attr C.posix_spawnattr_t
	C.posix_spawnattr_init(&attr)
	defer C.posix_spawnattr_destroy(&attr)

	C.posix_spawnattr_setflags(&attr, C.short(C.POSIX_SPAWN_SETSIGDEF))

	var sigset C.sigset_t
	C.sigfillset(&sigset)
	C.posix_spawnattr_setsigdefault(&attr, &sigset)

	// --- piece 4: posix_spawn_file_actions_t ---
	var facts C.posix_spawn_file_actions_t
	C.posix_spawn_file_actions_init(&facts)
	defer C.posix_spawn_file_actions_destroy(&facts)

	logPath := C.CString("/tmp/day33_merged.log")
	defer C.free(unsafe.Pointer(logPath))

	rc := C.posix_spawn_file_actions_addopen(
		&facts, 1, logPath,
		C.O_WRONLY|C.O_CREAT|C.O_TRUNC, 0644,
	)
	if rc != 0 {
		fmt.Println("addopen failed:", rc)
		return
	}

	// --- piece 5: the spawn call, fed by attr + facts ---
	path := C.CString("/bin/echo")
	defer C.free(unsafe.Pointer(path))

	arg0 := C.CString("echo")
	arg1 := C.CString("hello from the merged day33")
	defer C.free(unsafe.Pointer(arg0))
	defer C.free(unsafe.Pointer(arg1))

	argv := [3]*C.char{arg0, arg1, nil}

	var pid C.pid_t
	rc = C.posix_spawn(&pid, path, &facts, &attr, &argv[0], C.environ)
	if rc != 0 {
		fmt.Println("spawn failed, errno:", rc, C.GoString(C.strerror(rc)))
		return
	}
	fmt.Println("spawned pid:", int(pid))

	// --- piece 6: waitpid + status macros ---
	var status C.int
	C.waitpid(pid, &status, 0)

	if C.WIFEXITED(status) != 0 {
		fmt.Println("child exited with code:", int(C.WEXITSTATUS(status)))
	} else if C.WIFSIGNALED(status) != 0 {
		fmt.Println("child killed by signal:", int(C.WTERMSIG(status)))
	}

	data, _ := os.ReadFile("/tmp/day33_merged.log")
	fmt.Printf("child stdout (redirected to file): %s", data)
}

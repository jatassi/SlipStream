package smoke

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"os/user"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/joincode"
)

func joinCode() (string, error) {
	key, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", fmt.Errorf("make a Join Code: %w", err)
	}
	c, err := joincode.New(key, [joincode.SecretSize]byte{}, []netip.AddrPort{netip.MustParseAddrPort("127.0.0.1:9")})
	if err != nil {
		return "", fmt.Errorf("make a Join Code: %w", err)
	}
	return c.String(), nil
}

func sudo(args ...string) []string {
	if os.Geteuid() == 0 {
		return args
	}
	return append([]string{"sudo"}, args...)
}

type system struct {
	root            func(args ...string) []string
	as              func(user string, args ...string) []string
	install, remove []string
}

func (r *Run) smokeService(ctx context.Context, s system, k install.Kind) error {
	// The journal outlives the package, so only this install's records count.
	since := "@" + strconv.FormatInt(time.Now().Unix(), 10)
	if _, err := r.must(ctx, nil, s.root(s.install...)...); err != nil {
		return err
	}
	res, err := r.exec(ctx, nil, s.root("systemctl", "is-active", install.UnitName)...)
	if err != nil {
		return err
	}
	if state := strings.TrimSpace(res.stdout); state != "active" {
		return fmt.Errorf("after install, %s is %q, want active", install.UnitName, state)
	}
	if _, err := awaitReady(ctx, "journalctl -u slipstream", func() (string, error) {
		res, err := r.exec(ctx, nil, s.root("journalctl", "-u", install.UnitName, "--since", since, "-o", "cat", "--no-pager")...)
		return res.stdout, err
	}); err != nil {
		return err
	}
	st, err := r.statusOf(ctx, s.as(install.SystemUser, install.Executable, "status")...)
	if err != nil {
		return err
	}
	if err := st.want(k, "run"); err != nil {
		return err
	}
	if err := r.smokeLaunch(ctx, s, st.PID); err != nil {
		return err
	}
	code, err := joinCode()
	if err != nil {
		return err
	}
	res, err = r.exec(ctx, nil, s.root(install.Executable, "join", code)...)
	if err != nil {
		return err
	}
	owner := "data dir /var/lib/slipstream belongs to slipstream. Run: sudo -u slipstream slipstream join ..."
	if res.code != 3 || !strings.Contains(res.stderr, owner) {
		return fmt.Errorf("join as root: %s; want exit 3 and %q", res, owner)
	}
	if _, err := r.must(ctx, nil, s.root(s.remove...)...); err != nil {
		return err
	}
	if res, _ := r.exec(ctx, nil, s.root("systemctl", "is-active", install.UnitName)...); strings.TrimSpace(res.stdout) == "active" {
		return fmt.Errorf("after remove, %s is still active", install.UnitName)
	}
	if res, err := r.exec(ctx, nil, s.root("test", "-d", "/var/lib/slipstream")...); err != nil || res.code != 0 {
		return errors.New("removing the package deleted /var/lib/slipstream")
	}
	return nil
}

// launchCopy is the copy of the packaged program the service runs.
var launchCopy = path.Join("/var/lib/slipstream/bin", install.Executable)

// smokeLaunch checks launch run's adoption. A second package isn't at
// hand, so the smoke stands one in by changing the version in the seed's
// build stamp: a higher one is an upgrade, adopted again, and a lower one
// is a seed older than the copy, kept with one log line across restarts.
func (r *Run) smokeLaunch(ctx context.Context, s system, pid int) error {
	exe, err := r.must(ctx, nil, s.root("readlink", "/proc/"+strconv.Itoa(pid)+"/exe")...)
	if err != nil {
		return err
	}
	if strings.TrimSpace(exe) != launchCopy {
		return fmt.Errorf("the service runs %s, want the copy %s", strings.TrimSpace(exe), launchCopy)
	}
	packaged, err := r.versionOf(ctx, s)
	if err != nil {
		return err
	}
	if len(packaged) < 6 {
		return fmt.Errorf("the stamp's version %q is too short to stand in for another", packaged)
	}
	upgrade := "v9.0." + strings.Repeat("9", len(packaged)-5)
	if err := r.restartWithSeed(ctx, s, packaged, upgrade); err != nil {
		return err
	}
	if got, err := r.versionOf(ctx, s); err != nil || got != upgrade {
		return fmt.Errorf("after an upgrade to %s, the service runs %q: %w", upgrade, got, err)
	}
	since := "@" + strconv.FormatInt(time.Now().Unix(), 10)
	older := "v0.0." + strings.Repeat("1", len(packaged)-5)
	if err := r.restartWithSeed(ctx, s, upgrade, older); err != nil {
		return err
	}
	if err := r.restartWithSeed(ctx, s, older, older); err != nil {
		return err
	}
	if got, err := r.versionOf(ctx, s); err != nil || got != upgrade {
		return fmt.Errorf("after a seed older than the copy, the service runs %q, want %s: %w", got, upgrade, err)
	}
	res, err := r.exec(ctx, nil, s.root("journalctl", "-u", install.UnitName, "--since", since, "-o", "cat", "--no-pager")...)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("The packaged version %[1]s is older than the running version %[2]s. SlipStream keeps %[2]s.", older[1:], upgrade[1:])
	if n := strings.Count(res.stdout, line); n != 1 {
		return fmt.Errorf("the journal holds %q %d times across two starts, want once", line, n)
	}
	return nil
}

// versionOf is the version the service's copy is stamped with, which the
// seed runs for every command but launch.
func (r *Run) versionOf(ctx context.Context, s system) (string, error) {
	out, err := r.must(ctx, nil, s.as(install.SystemUser, install.Executable, "version")...)
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(out, "\n")
	return strings.TrimPrefix(first, install.Executable+" "), nil
}

// restartWithSeed stops the service, changes the seed's stamped version
// from one version to another of the same length, and starts it again.
func (r *Run) restartWithSeed(ctx context.Context, s system, from, to string) error {
	if _, err := r.must(ctx, nil, s.root("systemctl", "stop", install.UnitName)...); err != nil {
		return err
	}
	field := func(v string) string { return `"version":"` + v + `"` }
	script := "s/" + strings.ReplaceAll(field(from), ".", `\.`) + "/" + field(to) + "/g"
	if _, err := r.must(ctx, nil, s.root("sed", "-i", script, install.SystemExecutable)...); err != nil {
		return err
	}
	if _, err := r.must(ctx, nil, s.root("systemctl", "start", install.UnitName)...); err != nil {
		return err
	}
	deadline := time.Now().Add(waitFor)
	for {
		res, err := r.exec(ctx, nil, s.as(install.SystemUser, install.Executable, "status")...)
		if err != nil || res.code == 0 {
			return err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the service didn't respond within %s of its start: %s", waitFor, res)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for the service: %w", ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

func smokeDeb(ctx context.Context, r *Run, files []string) error {
	deb, err := r.path(files[0])
	if err != nil {
		return err
	}
	if res, _ := r.exec(ctx, nil, "dpkg", "-s", install.Executable); res.code == 0 {
		r.tidy(ctx, sudo("apt-get", "remove", "-y", install.Executable)...)
	}
	r.tidy(ctx, sudo("rm", "-rf", "/var/lib/slipstream")...)
	if _, err := r.must(ctx, nil, sudo("apt-get", "update")...); err != nil {
		return err
	}
	return r.smokeService(ctx, system{
		root:    sudo,
		as:      func(user string, args ...string) []string { return append([]string{"sudo", "-u", user}, args...) },
		install: []string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y", deb},
		remove:  []string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "remove", "-y", install.Executable},
	}, install.Deb)
}

const (
	rpmImage     = "slipstream-smoke-rockylinux8"
	rpmContainer = "slipstream-smoke-rpm"
)

const rpmDockerfile = `FROM rockylinux:8
RUN dnf -y install systemd sudo procps-ng && dnf clean all
CMD ["/usr/sbin/init"]
`

func smokeRPM(ctx context.Context, r *Run, files []string) error {
	rpm, err := r.path(files[0])
	if err != nil {
		return err
	}
	r.tidy(ctx, "docker", "rm", "-f", rpmContainer)
	build := command(ctx, nil, "docker", "build", "-t", rpmImage, "-")
	build.Stdin = strings.NewReader(rpmDockerfile)
	build.Stdout, build.Stderr = r.Log, r.Log
	if err := build.Run(); err != nil {
		return fmt.Errorf("build the Rocky Linux 8 image: %w", err)
	}
	if _, err := r.must(ctx, nil, "docker", "run", "-d", "--name", rpmContainer, "--privileged", "--cgroupns=host",
		"-v", "/sys/fs/cgroup:/sys/fs/cgroup:rw", "-v", filepath.Dir(rpm)+":/pkg:ro", rpmImage); err != nil {
		return err
	}
	defer r.tidy(context.WithoutCancel(ctx), "docker", "rm", "-f", rpmContainer)
	in := func(args ...string) []string { return append([]string{"docker", "exec", rpmContainer}, args...) }
	if err := r.awaitSystemd(ctx, in); err != nil {
		return err
	}
	return r.smokeService(ctx, system{
		root: in,
		as: func(user string, args ...string) []string {
			return in(append([]string{"sudo", "-u", user}, args...)...)
		},
		install: []string{"dnf", "install", "-y", "/pkg/" + filepath.Base(rpm)},
		remove:  []string{"dnf", "remove", "-y", install.Executable},
	}, install.RPM)
}

// awaitSystemd waits for the container's systemd to finish booting. Its
// bus is missing for the first moments, so is-system-running --wait alone
// can fail before it waits.
func (r *Run) awaitSystemd(ctx context.Context, in func(args ...string) []string) error {
	deadline := time.Now().Add(waitFor)
	for {
		res, err := r.exec(ctx, nil, in("systemctl", "is-system-running", "--wait")...)
		if err != nil {
			return err
		}
		// A container's missing devices leave systemd degraded, which is enough.
		state := strings.TrimSpace(res.stdout)
		if state == "running" || state == "degraded" {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("systemd in the container is %q after %s, want running", state, waitFor)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for systemd in the container: %w", ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

func (r *Run) userSession(ctx context.Context) ([]string, error) {
	u, err := user.Current()
	if err != nil {
		return nil, fmt.Errorf("find the current user: %w", err)
	}
	if _, err := r.must(ctx, nil, sudo("loginctl", "enable-linger", u.Username)...); err != nil {
		return nil, err
	}
	runtime := "/run/user/" + u.Uid
	deadline := time.Now().Add(waitFor)
	for !exists(filepath.Join(runtime, "bus")) {
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("no systemd user manager for %s: %s/bus is missing after enable-linger", u.Username, runtime)
		}
		time.Sleep(time.Second)
	}
	return []string{"XDG_RUNTIME_DIR=" + runtime}, nil
}

func (r *Run) removeUserService(ctx context.Context, env []string, k install.Kind) error {
	_, _ = r.exec(ctx, env, "systemctl", "--user", "disable", "--now", install.UnitName)
	unit, err := install.UserUnitPath(k, layout("linux"))
	if err != nil {
		return err
	}
	if err := os.Remove(unit); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove the earlier unit: %w", err)
	}
	_, _ = r.exec(ctx, env, "systemctl", "--user", "daemon-reload")
	dataDir, err := k.DefaultDataDir(layout("linux"))
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dataDir); err != nil {
		return fmt.Errorf("remove the earlier data dir: %w", err)
	}
	return nil
}

func (r *Run) smokeUserService(ctx context.Context, env []string, exe string, k install.Kind) error {
	out, err := r.must(ctx, env, exe, "service", "install", "--user")
	if err != nil {
		return err
	}
	if !strings.HasPrefix(out, "slipstream service running (PID ") {
		return fmt.Errorf("service install --user printed %q", out)
	}
	if out, _ := r.must(ctx, env, "systemctl", "--user", "is-active", install.UnitName); strings.TrimSpace(out) != "active" {
		return fmt.Errorf("after service install --user, %s is %q, want active", install.UnitName, strings.TrimSpace(out))
	}
	u, err := user.Current()
	if err != nil {
		return fmt.Errorf("find the current user: %w", err)
	}
	if out, _ := r.must(ctx, env, "loginctl", "show-user", u.Username, "--property=Linger"); strings.TrimSpace(out) != "Linger=yes" {
		return fmt.Errorf("linger is %q, want Linger=yes", strings.TrimSpace(out))
	}
	dataDir, err := k.DefaultDataDir(layout("linux"))
	if err != nil {
		return err
	}
	if _, err := awaitReady(ctx, dataDir, readFile(filepath.Join(dataDir, "logs", "slipstream.log"))); err != nil {
		return err
	}
	first, err := r.statusOf(ctx, exe, "status")
	if err != nil {
		return err
	}
	if err := first.want(k, "run"); err != nil {
		return err
	}
	if _, err := r.must(ctx, env, exe, "service", "install", "--user"); err != nil {
		return err
	}
	second, err := r.statusOf(ctx, exe, "status")
	if err != nil {
		return err
	}
	if second.PID != first.PID {
		return fmt.Errorf("a second service install --user restarted the Node: PID %d, then %d", first.PID, second.PID)
	}
	if _, err := r.must(ctx, env, exe, "service", "uninstall", "--user"); err != nil {
		return err
	}
	unit, err := install.UserUnitPath(k, layout("linux"))
	if err != nil {
		return err
	}
	if exists(unit) {
		return fmt.Errorf("service uninstall --user left %s", unit)
	}
	return nil
}

func smokeTarball(ctx context.Context, r *Run, files []string) error {
	archive, err := r.path(files[0])
	if err != nil {
		return err
	}
	env, err := r.userSession(ctx)
	if err != nil {
		return err
	}
	if err := r.removeUserService(ctx, env, install.Tarball); err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home directory: %w", err)
	}
	dir := filepath.Join(home, "slipstream-smoke")
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove the earlier tarball: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	if _, err := r.must(ctx, nil, "tar", "-xzf", archive, "-C", dir); err != nil {
		return err
	}
	exe := filepath.Join(dir, install.Executable+"-"+r.Manifest.Version, install.Executable)
	return r.smokeUserService(ctx, env, exe, install.Tarball)
}

func smokeAppImage(ctx context.Context, r *Run, files []string) error {
	image, err := r.path(files[0])
	if err != nil {
		return err
	}
	if _, err := exec.LookPath("fusermount3"); err != nil {
		if _, err := exec.LookPath("fusermount"); err != nil {
			return errors.New("an AppImage mounts itself through FUSE: install fuse3")
		}
	}
	env, err := r.userSession(ctx)
	if err != nil {
		return err
	}
	if err := r.removeUserService(ctx, env, install.AppImage); err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home directory: %w", err)
	}
	placed := filepath.Join(home, "Applications", filepath.Base(image))
	if err := copyExecutable(image, placed); err != nil {
		return err
	}
	if err := r.smokeUserServiceUnit(ctx, env, placed); err != nil {
		return err
	}
	return r.smokeBrowserOpen(ctx, placed)
}

func (r *Run) smokeUserServiceUnit(ctx context.Context, env []string, image string) error {
	if err := r.smokeUserService(ctx, env, image, install.AppImage); err != nil {
		return err
	}
	if _, err := r.must(ctx, env, image, "service", "install", "--user"); err != nil {
		return err
	}
	unitPath, err := install.UserUnitPath(install.AppImage, layout("linux"))
	if err != nil {
		return err
	}
	dataDir, err := install.AppImage.DefaultDataDir(layout("linux"))
	if err != nil {
		return err
	}
	unit, err := os.ReadFile(unitPath)
	if err != nil {
		return fmt.Errorf("read the AppImage's unit: %w", err)
	}
	if want := install.UserUnit(image, dataDir); string(unit) != want {
		return fmt.Errorf("the AppImage's unit is %q, want %q", unit, want)
	}
	_, err = r.must(ctx, env, image, "service", "uninstall", "--user")
	return err
}

func (r *Run) smokeBrowserOpen(ctx context.Context, exe string) error {
	stubDir, err := os.MkdirTemp("", "slipstream-browser-")
	if err != nil {
		return fmt.Errorf("create the browser stub: %w", err)
	}
	defer func() { _ = os.RemoveAll(stubDir) }()
	opened := filepath.Join(stubDir, "opened")
	stub := filepath.Join(stubDir, "browser")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" >> "+strconv.Quote(opened)+"\n"), 0o755); err != nil {
		return fmt.Errorf("write the browser stub: %w", err)
	}
	dataDir, err := install.AppImage.DefaultDataDir(layout("linux"))
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dataDir); err != nil {
		return fmt.Errorf("remove the earlier data dir: %w", err)
	}
	app := command(ctx, []string{"DISPLAY=:99", "BROWSER=" + stub}, exe, "app")
	app.Stdout, app.Stderr = r.Log, r.Log
	r.logf("+ %s app\n", exe)
	if err := app.Start(); err != nil {
		return fmt.Errorf("start %s app: %w", exe, err)
	}
	running, exitedEarly := context.WithCancelCause(ctx)
	defer exitedEarly(nil)
	exited := make(chan error, 1)
	go func() {
		err := app.Wait()
		exited <- err
		cause := fmt.Errorf("%s app exited 0 before the smoke stopped it", exe)
		if err != nil {
			cause = fmt.Errorf("%s app exited: %w", exe, err)
		}
		exitedEarly(cause)
	}()
	l, err := awaitReady(running, dataDir, readFile(filepath.Join(dataDir, "logs", "slipstream.log")))
	if err == nil {
		err = awaitFile(running, opened, l.setupURL)
	}
	if err == nil && !strings.Contains(l.setupURL, "/setup#code="+l.setupCode) {
		err = fmt.Errorf("the setup page record holds %q, not the ready line's code %s", l.setupURL, l.setupCode)
	}
	if _, stopErr := r.must(ctx, nil, exe, "stop"); err == nil {
		err = stopErr
	}
	select {
	case waitErr := <-exited:
		if err == nil && waitErr != nil {
			err = fmt.Errorf("%s app after stop: %w", exe, waitErr)
		}
	case <-time.After(waitFor):
		_ = app.Process.Kill()
		if err == nil {
			err = fmt.Errorf("%s app still runs %s after stop", exe, waitFor)
		}
	}
	return err
}

func copyExecutable(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(dst), err)
	}
	if err := os.WriteFile(dst, data, 0o755); err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	return nil
}

const (
	dockerContainer = "slipstream-smoke"
	dockerVolume    = "slipstream-smoke-config"
	dockerUID       = "1001"
	relayContainer  = "slipstream-smoke-relay"
	relayVolume     = "slipstream-smoke-relay-config"
	relayUID        = "1000"
)

func smokeDocker(ctx context.Context, r *Run, files []string) error {
	dir, err := r.path(files[0])
	if err != nil {
		return err
	}
	image := "slipstream-smoke:" + r.Manifest.Version
	if _, err := r.must(ctx, nil, "docker", "build", "-t", image, dir); err != nil {
		return err
	}
	if err := smokeDockerBridge(ctx, r, image); err != nil {
		return err
	}
	return smokeDockerHost(ctx, r, image)
}

// startContainer's func removes the container and its volume.
func startContainer(ctx context.Context, r *Run, image, name, volume, uid string, flags ...string) (logged, func(), error) {
	remove := func(ctx context.Context) {
		r.tidy(ctx, "docker", "rm", "-f", name)
		r.tidy(ctx, "docker", "volume", "rm", volume)
	}
	remove(ctx)
	argv := append([]string{"docker", "run", "-d", "--name", name, "-e", "PUID=" + uid, "-e", "PGID=" + uid, "-v", volume + ":/config"}, flags...)
	if _, err := r.must(ctx, nil, append(argv, image)...); err != nil {
		return logged{}, nil, err
	}
	cleanup := func() { remove(context.WithoutCancel(ctx)) }
	ready, err := awaitReady(ctx, "docker logs", func() (string, error) {
		res, err := r.exec(ctx, nil, "docker", "logs", name)
		return res.stdout + res.stderr, err
	})
	if err != nil {
		cleanup()
		return logged{}, nil, err
	}
	return ready, cleanup, nil
}

func smokeDockerBridge(ctx context.Context, r *Run, image string) error {
	_, cleanup, err := startContainer(ctx, r, image, dockerContainer, dockerVolume, dockerUID)
	if err != nil {
		return err
	}
	defer cleanup()
	owner, err := r.must(ctx, nil, "docker", "exec", dockerContainer, "stat", "-c", "%u", "/config/node.key")
	if err != nil {
		return err
	}
	if strings.TrimSpace(owner) != dockerUID {
		return fmt.Errorf("/config/node.key belongs to %s, want PUID %s", strings.TrimSpace(owner), dockerUID)
	}
	hint := "docker exec -u " + dockerUID + " <container> slipstream status"
	if err := r.expect(ctx, 3, hint, "docker", "exec", dockerContainer, install.Executable, "status"); err != nil {
		return err
	}
	st, err := r.statusOf(ctx, "docker", "exec", "-u", dockerUID, dockerContainer, install.Executable, "status")
	if err != nil {
		return err
	}
	if err := st.want(install.Docker, "run"); err != nil {
		return err
	}
	if _, err := r.must(ctx, nil, "docker", "stop", dockerContainer); err != nil {
		return err
	}
	code, err := r.must(ctx, nil, "docker", "inspect", "-f", "{{.State.ExitCode}}", dockerContainer)
	if err != nil {
		return err
	}
	if strings.TrimSpace(code) != "0" {
		return fmt.Errorf("docker stop left exit code %s, want 0", strings.TrimSpace(code))
	}
	return nil
}

// smokeDockerHost starts the image as a Relay Node would run on a VPS, with
// host networking and the default PUID, and checks that the Node runs as
// that user with the capability to bind port 443.
func smokeDockerHost(ctx context.Context, r *Run, image string) error {
	ready, cleanup, err := startContainer(ctx, r, image, relayContainer, relayVolume, relayUID, "--network", "host")
	if err != nil {
		return err
	}
	defer cleanup()
	proc, err := r.must(ctx, nil, "docker", "exec", relayContainer, "cat", "/proc/"+strconv.Itoa(ready.pid)+"/status")
	if err != nil {
		return err
	}
	return bindsPrivilegedPorts(proc, relayUID)
}

const capNetBindService = 10

func bindsPrivilegedPorts(procStatus, uid string) error {
	fields := map[string][]string{}
	for line := range strings.SplitSeq(procStatus, "\n") {
		name, value, ok := strings.Cut(line, ":")
		if ok {
			fields[name] = strings.Fields(value)
		}
	}
	if ids := fields["Uid"]; len(ids) == 0 || ids[0] != uid {
		return fmt.Errorf("the Node runs as uid %v, want PUID %s", ids, uid)
	}
	for _, set := range []string{"CapEff", "CapAmb"} {
		v := fields[set]
		if len(v) != 1 {
			return fmt.Errorf("/proc status has no %s line", set)
		}
		caps, err := strconv.ParseUint(v[0], 16, 64)
		if err != nil {
			return fmt.Errorf("read %s %q: %w", set, v[0], err)
		}
		if caps&(1<<capNetBindService) == 0 {
			return fmt.Errorf("the Node's %s is %s, which lacks cap_net_bind_service, so it can't bind port 443", set, v[0])
		}
	}
	return nil
}

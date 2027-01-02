package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/SisyphusMD/archiver/internal/entrypoint"
)

const usageText = `Usage: archiver {backup|maintenance|drill|deep-check|kit-drill|doctor|notify test|recover|stop|pause|resume|logs|status [--json]|health --backups|migrate hooks|mirror|forget|recovery-kit|envelope|restore|auto-restore|auto-restore-all|snapshot-exists|init|healthcheck|completion|help}
Note:
  backup runs the backup pipeline (hooks -> backup -> copies); add --detach to run it in the background.
  maintenance runs per-storage check + prune now (normally scheduled via MAINTENANCE_SCHEDULE); 'maintenance exhaustive' forces the full-listing prune; 'maintenance --dry-run' shows what each prune would delete, and deletes nothing.
  recover KIT [--yes] [--hook] [--out DIR] rebuilds keys, secrets and configuration from a downloaded recovery kit on a fresh host and restores every service.
  doctor [--notify] checks configuration, secrets, storages (read-only), the container and how current backups, copies, the kit and drills are; --notify also sends a test notification.
  status --json prints everything status shows, and backup health, as JSON.
  health --backups prints backup health (OK, DEGRADED or FAILING) and why, exiting 0, 1 or 2 for monitors; healthcheck stays the container's liveness check.
  notify test sends one message to every notification destination, saying which events it receives.
  deep-check [STORAGE] reads and verifies every chunk; no argument selects storages with STORAGE_TARGET_N_DEEP_CHECK schedules.
  kit-drill [STORAGE] fetches and decrypts offsite kits with envelope credentials (KIT_DRILL_SCHEDULE, unset: off); stop drill, pause and resume also control it.
  drill --named NAME runs a configured named restore drill now.
  drill [SERVICE] [STORAGE] restores newest revisions into RESTORE_DRILL_DIR, checks them and deletes them (normally scheduled via RESTORE_DRILL_SCHEDULE).
  stop takes an optional target (backup|maintenance|drill|deep-check|all, default all) and --immediate.
  resume may be used in combination with logs.
  mirror --dry-run shows what the copy workers' next mirror pass would delete on each secondary; mirror --allow-large lets one pass within 24 hours delete the revisions the cap refuses now, and lists them; mirror --cancel-allow-large takes that back.
  forget NAME... [--yes] deletes the snapshots of services this host no longer backs up from every storage (a service name or a whole snapshot ID); 'maintenance exhaustive' then frees their chunks.
  migrate hooks [DIR...] converts each service's service-backup-settings.sh into executable pre-backup/post-backup hooks and a filters file.
  recovery-kit uploads the encrypted recovery kit to every storage target; 'recovery-kit force' re-uploads even if unchanged.
  envelope [DIR] writes the printable break-glass envelope (default /opt/archiver/envelope); 'envelope confirm' records it as printed.
  pause|logs|status|restore|auto-restore|auto-restore-all|snapshot-exists|healthcheck|help cannot have further arguments.
  auto-restore and snapshot-exists are non-interactive and driven by environment variables.
  completion bash|zsh|fish prints shell completions for these commands.
`

// flagGuard answers --help/-h after any command with the usage, and refuses an unknown option where
// a command takes a service or storage name, before that command runs: 'drill --help' once ran a
// drill of a service called "--help" and raised a failed-drill incident.
func flagGuard(args []string) (int, bool) {
	if len(args) < 2 {
		return 0, false
	}
	for _, a := range args[1:] {
		if a == "--help" || a == "-h" {
			fmt.Print(usageText)
			return 0, true
		}
	}
	switch args[0] {
	case "drill", "kit-drill", "deep-check":
		for i, a := range args[1:] {
			if strings.HasPrefix(a, "-") && (args[0] != "drill" || i != 0 || a != "--named") {
				fmt.Fprintf(os.Stderr, "archiver %s: unknown option %q\n", args[0], a)
				fmt.Print(usageText)
				return 2, true
			}
		}
	}
	return 0, false
}

// usage handles every command line no command took: help, or a mistake, which it names
// before the usage (exit 1). A removed command says what replaced it.
func usage(args []string) int {
	if len(args) == 0 {
		fmt.Println("No arguments provided.")
		fmt.Print(usageText)
		return 1
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "help":
		if len(rest) == 0 {
			fmt.Print(usageText)
			return 0
		}
	case "start", "restart":
		fmt.Fprintf(os.Stderr, "'%s' was removed. Use 'archiver backup --detach' to run a backup in the background\n(and 'archiver stop backup' first if you were restarting). Pruning moved to 'archiver maintenance'.\n", cmd)
		return 1
	case "bundle":
		fmt.Fprint(os.Stderr, entrypoint.BundleHelp)
		return 2
	case "migrate":
		if len(rest) == 0 || rest[0] != "hooks" {
			fmt.Fprint(os.Stderr, entrypoint.BundleHelp)
			return 2
		}
	case "backup":
		for _, a := range rest {
			switch a {
			case "prune", "retain":
				fmt.Fprintf(os.Stderr, "'%s' was removed: backups no longer prune. Pruning runs on MAINTENANCE_SCHEDULE or via 'archiver maintenance'.\n", a)
				return 1
			case "--detach", "-d":
			default:
				fmt.Printf("'%s' is not valid for 'archiver backup' (allowed: --detach).\n", a)
			}
		}
	case "stop":
		targets := 0
		for _, a := range rest {
			switch a {
			case "backup", "maintenance", "drill", "deep-check", "all":
				targets++
			case "--immediate":
			default:
				fmt.Printf("'%s' is not valid for 'archiver stop' (allowed: backup, maintenance, drill, deep-check, all, --immediate).\n", a)
				fmt.Print(usageText)
				return 1
			}
		}
		if targets > 1 {
			fmt.Println("'archiver stop' takes at most one target (backup|maintenance|drill|deep-check|all).")
		}
	case "resume":
		fmt.Printf("'%s' is not valid for 'archiver resume'.\n", strings.Join(rest, " "))
	case "envelope":
		fmt.Println("'envelope' takes at most one argument: an output directory, or confirm.")
	case "recovery-kit":
		fmt.Println("'recovery-kit' takes at most one argument: force.")
	case "maintenance":
		fmt.Println("'maintenance' takes at most one argument: exhaustive or --dry-run.")
	case "health":
		fmt.Println("'health' takes one argument: --backups.")
	case "notify":
		fmt.Println("'notify' takes one argument: test.")
	case "pause", "logs", "status", "restore", "auto-restore", "auto-restore-all", "snapshot-exists", "healthcheck":
		fmt.Printf("'%s' cannot have further arguments.\n", cmd)
	default:
		fmt.Printf("Unknown command: %s\n", cmd)
	}
	fmt.Print(usageText)
	return 1
}

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ttr/internal/deck"
	"ttr/internal/theme"
)

// `ttr sync` — mirroring your decks to a git remote you own.
//
// It is plain git and nothing else: the decks directory is already a git
// repository, and syncing is fetch + merge + push to a remote you point it at.
// That keeps it host-agnostic — GitHub, Codeberg, GitLab, a box in your
// cupboard — and free of any dependency beyond the git that versions the decks
// already. ttr can't create the remote for you (only a host's own UI or CLI
// does that), so setup is: make one empty private repo, connect it, sync.
//
// Setting it up is a terminal job; the recurring sync is also on the s key in
// the decks panel. Both ends call deck.Sync — this file is only the words.

const syncUsage = `Usage:
  ttr sync                  Pull and push your decks
  ttr sync remote <url>     Connect a git remote you own
  ttr sync status           Show what's connected, and what's ahead or behind
  ttr sync off              Disconnect
  ttr sync public <url>     Connect a second, public remote for your public decks
  ttr sync public off       Stop publishing

Your decks directory is one git repository, so syncing is git pull + push of
your whole collection to a remote you own. Make one empty, private repo on any
host — GitHub, Codeberg, GitLab, self-hosted — then connect it. Inside the app,
space s syncs.

Public decks go to a repository of their own, which anyone can read and
follow: P in the lists panel makes a folder (or a top-level list) public, and
every sync then mirrors the public ones there. Make an empty public repo for
them, and connect it with ttr sync public.`

func runSync(args []string) {
	if len(args) == 0 {
		doSync()
		return
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Println(syncUsage)
	case "remote", "connect", "init", "url":
		syncConnect(args[1:])
	case "status":
		syncStatus()
	case "off", "disconnect", "remove":
		syncOff()
	case "public":
		syncPublic(args[1:])
	default:
		fmt.Println(syncUsage)
		os.Exit(1)
	}
}

// setupGuide is what to do when nothing is connected yet. It leads with the one
// step ttr can't do for you — creating the repo — and insists it be private,
// since these are your decks.
func setupGuide() {
	dim := lipgloss.NewStyle().Foreground(theme.TextMuted)
	fmt.Println("To sync, create one empty, private repository on any git host")
	fmt.Println("(GitHub, Codeberg, GitLab, self-hosted), then connect it:")
	fmt.Println()
	fmt.Println("  ttr sync remote <url>")
	fmt.Println("  ttr sync")
	fmt.Println()
	fmt.Println(dim.Render("e.g. ttr sync remote git@codeberg.org:you/mtg-decks.git"))
	fmt.Println(dim.Render("ttr pushes your whole collection; s in the decks panel syncs too."))
}

// doSync is the bare `ttr sync`: the same thing space s does in the app,
// the public decks included.
func doSync() {
	_, public := deck.PublicRemote()
	if !deck.SyncConfigured() && !public {
		setupGuide()
		os.Exit(1)
	}
	if deck.SyncConfigured() {
		fmt.Println("Syncing…")
		res, err := deck.Sync()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		fmt.Println(res.Summary())
	}
	if public {
		fmt.Println("Publishing…")
		res, err := deck.Publish()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		fmt.Println(res.Summary())
	}
}

// syncPublic sets the public repository, or forgets it.
func syncPublic(args []string) {
	dim := lipgloss.NewStyle().Foreground(theme.TextMuted)
	if len(args) == 0 {
		if url, ok := deck.PublicRemote(); ok {
			fmt.Println("Public decks go to", url)
		} else {
			fmt.Println("No public repository. Make an empty public one, then:")
			fmt.Println()
			fmt.Println("  ttr sync public <url>")
		}
		return
	}
	if args[0] == "off" {
		if err := deck.ConnectPublic(""); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		fmt.Println("Publishing is off. The public repository keeps what it has.")
		return
	}
	url := strings.Join(args, " ")
	if err := deck.ConnectPublic(url); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	fmt.Println("Public decks go to", url)
	fmt.Println(dim.Render("P in the lists panel makes a deck public; `ttr sync` publishes."))
}

// syncConnect points ttr at a remote. With no URL it explains how to get one,
// since "how do I set this up" is the likeliest reason to type it bare.
func syncConnect(args []string) {
	if len(args) < 1 {
		setupGuide()
		return
	}
	url := strings.Join(args, " ")
	if err := deck.Connect(url, ""); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	fmt.Printf("Connected to %s\n", url)
	fmt.Println(lipgloss.NewStyle().Foreground(theme.TextMuted).
		Render("Now run `ttr sync` to push your decks."))
}

func syncStatus() {
	if url, ok := deck.PublicRemote(); ok {
		defer func() {
			head := lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
			fmt.Printf("%s %s (%d public)\n", head.Render("public"), url, len(deck.PublicDecks()))
		}()
	}
	url, branch, ok := deck.SyncRemote()
	if !ok {
		fmt.Println("Not connected.")
		fmt.Println()
		setupGuide()
		return
	}

	head := lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	dim := lipgloss.NewStyle().Foreground(theme.TextMuted)
	fmt.Printf("%s %s\n", head.Render("remote"), url)
	fmt.Printf("%s %s\n", head.Render("branch"), branch)

	fmt.Println(dim.Render("checking the remote…"))
	st, err := deck.Status()
	if err != nil {
		fmt.Println(dim.Render("couldn't reach it: " + err.Error()))
		return
	}
	switch {
	case !st.HasRemoteBranch:
		fmt.Println(dim.Render("nothing pushed yet — run `ttr sync`"))
	case st.Ahead == 0 && st.Behind == 0:
		fmt.Println(dim.Render("in sync"))
	default:
		fmt.Printf("%d to push, %d to pull — run `ttr sync`\n", st.Ahead, st.Behind)
	}
}

func syncOff() {
	if !deck.SyncConfigured() {
		fmt.Println("Syncing wasn't set up.")
		return
	}
	if err := deck.Disconnect(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	fmt.Println("Disconnected. Your decks and their history are untouched.")
}

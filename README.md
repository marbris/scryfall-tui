<div align="center">

# Tutor

**Build Magic: The Gathering decks in the terminal.**

![License: MIT](https://img.shields.io/badge/license-MIT-green)
![Platform: Linux · macOS](https://img.shields.io/badge/platform-Linux%20%C2%B7%20macOS-blue)
![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)

![A Scryfall search, the deck being built, and the card info panel side by side](screenshots/hero.png)

</div>

## What is this?

Tutor is a deck-building tool for Magic: The Gathering. It runs in the terminal, it's driven by the
keyboard, and the command is `ttr`.

I search for cards on Scryfall and build decks on Moxfield. I'm grateful to the people who make them.
But working between two web interfaces is a headache, so I made my own deck-building app. Here are my
favorite things about it:

- Keyboard only. Card searches and decks sit side by side, and a card goes into the deck with `a`.
- Every deck is a plain text file in git. Every version is kept, and you can sync them to any git host.
- You can see the Scryfall Tagger oracle tags of every card, and count your deck by them.
- Tagging in bulk, and global tags that count in every deck.
- Filtering a deck by combinations of tags and properties: AND, OR, NOT.
- Your own theme colors.

## Why I made it

Scryfall, EDHREC, Moxfield and Scryfall Tagger are pillars of the Magic community. Tutor wouldn't be
possible without them. This is how I used them before.

I go to Scryfall and search for a commander in the general area. I want to build a Jund aristocrats
deck where power matters:

```
f:edh is:commander id=rbg o:power
```

I look through the cards and pick Ziatora, the Incinerator. I go to Moxfield and create the deck with
the commander. Then I start copying card names from Scryfall into Moxfield, jumping between Scryfall
queries in different browser tabs:

```
f:edh id:rbg o:power otag:removal
f:edh id:rbg o:power otag:protection
f:edh id:rbg o:power otag:ramp
f:edh id:rbg o:"sacrifice this at end of turn"
f:edh id:rbg o:copy
f:edh id:rbg t:creature order:power direction:desc
```

Somewhere in there I'm googling rules and reading the MTG wiki and Reddit.

At around 120 non-land cards in the main deck and 150 in considering, I start tagging: ramp, removal,
protection, etb, etb-has, etb-likes, etb-gives, flying-has, flying-gives, sac-eot, sac-outlet.

Days and weeks go by, adding cards and tagging. Now there are 150 non-land cards in the main deck and
200 in considering. I have no idea how many cards are in both. I have no idea how many of the cards
with flying are tagged as having flying. It's a mess.

Time to start from scratch. I make a new deck on Moxfield, copy over all the cards and tags, put
everything in considering, and move them back one card at a time with a grand strategy in mind. I need:

```
10 removal
10 ramp
 5 board wipes
20 creatures with high power
10 disposable creatures with high power
10 cards that like sacrificing high-power creatures
10 cards that like seeing high-power creatures enter and leave
10 cards that pump them
```

That's more than the 63 non-land slots, so the cards have to do several jobs each. Moxfield groups
the deck by tag, and that's all it can do with the tags. I can't ask it which of my ramp cards are
also creatures, or which cards hold two jobs.

### With Tutor

The Scryfall search and the deck sit side by side in one window. I scroll the search, and the card's
text, rulings and tags show beside it. `a` puts a card in the deck. When I want the next query, `i`
edits the search in place, and the deck stays where it is.

The cards already know their Scryfall Tagger tags, so I don't have to tag removal by hand. My own tags
go on many cards at once. And the statistics panel answers the questions Moxfield couldn't: open it,
pick *creature* AND *ramp*, and the deck narrows to those cards with the counts redrawn for them.

## How it's organized

Tutor is a row of panels, with an info panel on the right that describes whatever is highlighted.
`h` `l` (or the arrow keys) move between panels, `j` `k` move within one.

| Keys | Opens |
| --- | --- |
| `space d` | your lists: local decks, Moxfield decks, global tags |
| `space f` | a card search |
| `space r` | the comprehensive rules |
| `space n` | a copy of the panel you're in, to sort or filter another way. Two panels on one list stay the same list |

From the lists panel you open a local list in a panel of its own. In a search panel you search
every card there is and get a list of results.

One of your local lists is the **editing list**. It has its own border color, and `e` `E` choose
which one it is. `a` adds the highlighted card to it and `x` removes it, from whichever panel you're
in, so you can add from a search two panels over. A card brought in from another of your lists comes
with its tags. If the editing list already has it, it only takes the tags; `a` gives another copy
only in the editing list itself. Cards that are already in the editing list are marked in the other
panels.

`?` shows every key for wherever you are. `space` shows the menu. `q` quits.

![A search panel beside the editing deck, with cards already in the deck marked](screenshots/add-to-deck.png)

### Searching

Tutor downloads every card and every English printing from Scryfall once a week (about 80 MB,
67 MB kept on disk) and searches them on your machine. A search takes a few milliseconds and needs
no connection. It takes a part of Scryfall's syntax, the same as `/` below, and plain words match
the card's name, as they do on Scryfall:

```
t:creature  o:"draw a card"  mv<=3  pow>=4  c:rg  id:gruul  r>=rare  usd<5
f:commander  kw:flying  set:mh3  otag:ramp  is:commander  !"sol ring"
-t:land  (t:instant or t:sorcery)
```

`set:` and `r:` match any printing of a card. `is:commander` is what can be your commander: a
legendary creature, a Background, a legendary Vehicle or Spacecraft with power, or a card that
says so. A word Tutor doesn't know, like `a:"rk post"` or `year>2020`, is named along the bottom,
and the rest of the query still runs. `alt+enter` sends the query to Scryfall instead. `ctrl+o`
and `ctrl+r` choose the order, and the first 1,000 cards are kept; the header says how many
matched.

`ctag:` uses a filter you kept as a tag (see [Filters as tags](#filters-as-tags)): it is searched
as the filter it keeps, so with `ramp` kept as `otag:ramp -t:land -o:gold -o:treasure mv<=4`,
`ctag:ramp c:g` finds green ramp of four or less. `tab` after `ctag:` or `otag:` completes the
name. A tag kept with statistics categories can't be searched, and is named along the bottom.

Until the first download has landed, or with it turned off in the settings, searches go to
Scryfall. A card newer than the last download is still found when a deck names it: decks look up
what the download doesn't have on Scryfall.

### Filtering

`/` narrows the list in front of you as you type. Plain words match the name, the text, the type
line and the tags. It takes the same syntax as a search, over the cards in the list, and `tag:`
for your own tags, including the global tags, and `ctag:` for a filter kept as a tag
(`ctag:"real ramp"`, see below). Anything it doesn't know is matched as plain text. `tab` after
`tag:`, `ctag:` or `otag:` completes the name.

### Sorting

Every list has two sorts. `.` cycles the first one, which fills the column on the right: mana value,
color, type, power, toughness, EDHREC rank, price, rarity. `,` cycles the second one, which breaks
ties and colors the names. Sorted by mana value and then by type, the curve reads from top to bottom
with the creatures at each cost together. `alt+.` and `alt+,` reverse them.

The *inclusion* sort puts the cards already in your editing list first, then the ones in another
list on screen, then the rest.

`space .` sorts every other list on screen the way this one is sorted, and takes each to the same
place: on a 1-mana creature, sorted by mana value and then type, every list scrolls to its first
1-mana creature (or to what would come after one).

![A search sorted by mana value and then by type, names colored by type](screenshots/sorts.png)

## Git version control

Your whole library is a git repository. Each list is a plain text file, every saved version is kept,
any version can be brought back, and the library can be synced to a remote like GitHub.

`w` commits the active list. `space w` commits every list with changes. Edits are written to the file
as you make them, so nothing is lost if you forget.

You can have Tutor open in several terminals at once. An edit to a list in one shows in the others
within a second, and edits to the same list from two of them are merged card by card. If both
changed the same card, the later edit wins. The same goes for a list edited in a text editor while
Tutor has it open.

To see a list's history:

1. `space d` to open the lists panel.
2. `j` `k` to scroll to the list.
3. `gv` to see its versions, with the diff of each one in the info panel.
4. `r` to go back to that version, or `c` to make a copy of it.

![A deck's version history, with the diff of the selected version in the info panel](screenshots/deck-git.png)

To sync, make an empty **private** repository on any git host (GitHub, Codeberg, GitLab, your own
server) and connect it once: in the settings (`space c`), `enter` on *git remote*, or from the shell:

```bash
ttr sync remote git@github.com:you/mtg-decks.git
```

After that, `space s` (or `ttr sync`) pushes your library and pulls in what you changed on another
machine. If the same list was changed in two places, git reports a conflict for you to resolve. It
never overwrites one side silently.

## Moxfield

You can browse anyone's public Moxfield decks and make local copies of them.

1. `space d` to open the lists panel.
2. `i`, and type a Moxfield username (or paste a deck URL).
3. `j` `k` to scroll through their public decks.
4. `enter` to open a deck in a new panel to the left, `c` to make a local copy of the main deck, or `C` to copy the main deck
   and its considering list.

The people and decks you follow stay under a `moxfield` folder at the top of the lists panel.
Opening a person's folder asks Moxfield for their decks again, so a deck they made since shows up
(Moxfield's search can take a few minutes to list a new one).

![The lists panel with local decks and followed Moxfield decks](screenshots/decks.png)

<!-- recording: following a Moxfield user and copying a deck -->

## Statistics

The statistics open as a column of their own, left of the card view, and show bar charts of a list: your tags, card types, colors, mana values (X
spells get a row of their own), rarity, price, and last the Scryfall Tagger tags. `enter` on a card
type opens it into the subtypes in the list: the creature types under Creature, Equipment under
Artifact. Each group starts folded to its heading; `enter` opens it (a folded group says how many of
its rows are in the filter), and Tutor remembers which are open. Build a filter from the rows, and the list and the bars narrow to the cards that match.

| Key | Does |
| --- | --- |
| `s` | open (or close) the statistics of the active list |
| `S` | open the statistics of the editing list |
| `ctrl+j` `ctrl+k` | walk through the rows |
| `enter` | on a group's heading: open or fold the group |
| `ctrl+a` | add AND *row* to the filter |
| `ctrl+o` | add OR *row* to the filter |
| `ctrl+n` | add AND NOT *row* to the filter |
| `ctrl+x` | take *row* out of the filter |
| `ctrl+b` | clear the filter |
| | on a row already in the filter, `ctrl+a` `ctrl+o` `ctrl+n` switch it to that join; the same key twice takes it out |
| `ctrl+p` | show the odds of drawing each row in your opening hand |
| `ctrl+t` | on a Scryfall Tagger tag or any other category (*Red*, *Human*, *3*): show it among your tags (again: take it out) · on a filter kept as a tag: take it out |
| `tab` | on your tags: sort them by name or by count · on Scryfall Tagger: the smallest tags, flat, or the tree |

The list keeps its own keys while the panel is open, and `J` `K` still scroll the card beside it: `j` `k` move through the cards, `a` `x` add
and remove, `esc` clears the filters a step at a time, `h` `l` move between lists and `e` `E`
change the editing list. Only `s` closes the statistics.

For example, `s`, then `ctrl+a` on *creature*, `ctrl+o` on *artifact* and `ctrl+n` on *ramp* filters
the list to `(creature OR artifact) AND NOT ramp`.

![The statistics panel, filtered to a combination of categories](screenshots/stats-filter.png)

`ctrl+p` swaps the counts for the chance of at least one card from each row in your opening seven. Press
it again for at least two, three or four.

![Opening-hand odds for each tag, type and color](screenshots/odds.png)

### Filters as tags

A filter you use often can be kept as a tag. Filter a list with `/`, the statistics or both, press
`T f` and give it a name: `otag:ramp -o:treasure` with *Creature* taken out could be `real ramp`.
It then sits among the tags in every list, in a color of its own, counting the cards the filter
would keep, and it follows your edits as you make them. Its filter shows under it when it's
highlighted in the statistics, the info panel lists it with the card's tags, and `F` and the
statistics filter by it like any other tag, as does `ctag:"real ramp"` in `/` and in a search (a
filter kept as a tag can use one too). Keeping a filter under a name you've used replaces it; `ctrl+t` on its row in
the statistics takes it out. Every one is listed in the `global tags` folder of the lists panel,
with its filter in the info panel, and `d` there takes it out too, even one that counts nothing in
the lists you have open. Nothing is written into your lists.

`ctrl+t` on any category in the statistics keeps that one category as a tag the same way, named as a
search would write it: *Red* becomes `c:r`, *Human* `t:human`, mana value *3* `mv=3`.

## Tagging

- Tag many cards at once.
- Every list you have open lends its tags to the others, and you can pin lists so they always do.
- Bring tags from one list, from Scryfall Tagger or from the global tags into the list you're editing.

Tags are written at the end of a card's line in the list file: `1 Lightning Bolt (2xm) 141 [removal, burn]`.
Without the tags, a list pastes straight into Moxfield or Archidekt.

### Global tags

The tags on a list describe that list, and they also set the vocabulary while you work. Every list
open on screen lends its tags to the others: if one list says Sol Ring is `ramp`, Sol Ring counts as
`ramp` in every other open list too. That holds in the statistics, `/` and `tag:` filters, tag
completion and the info panel. These are the **global tags**. They're never written into a list
unless you ask (`T g`).

- `space t` on a list stops it lending its tags, and again starts it. A list always sees its own
  tags.
- `t` in the lists panel **pins** a list to the global tags, so it lends even when it isn't open.
  Pinned lists show under a `global tags` folder at the top, with the filters kept as tags. `d` on
  a list there unpins it, as `t` does; the list itself is only deleted from its own row.

In the statistics, a tag that only another list gives is drawn in its own color. A tag that both
this list and another give opens with `enter` into `this list` and `other lists`.

### Tagging the editing list

Every tagging key changes the **editing list**. The list in front of you only says which cards.
`t`, `a` and `A` work on the highlighted card or the ones selected with `v`. `T` works on a whole
list: the cards selected with `v`, or every card showing, so filter first to bring only some.

| Keys | Does |
| --- | --- |
| `t` | tag the cards in the editing list (`ramp draw` adds two, `-draw` takes one off; `tab` completes) |
| `a` | add the cards, with their tags. A card the editing list has only takes the tags |
| `A` | the same, and tag them too (the last tag is filled in, so `A enter` repeats it) |
| `T t` | this list's tags onto the editing list, for the cards it has |
| `T a` | the same, and the cards it doesn't have are added with their tags |
| `T o` | Scryfall Tagger's tag, as `otag-…`, on the editing list's cards that have it |
| `T O` | the same, and every other card with that tag is added |
| `T g` | the global tags, written into the editing list |
| `T X` | clear every tag from the editing list's copies of this list's cards (or the `v` picks) |
| `T r` | rename a tag on every card of the editing list: type `old/new` (`tab` completes) |
| `T f` | keep this list's filter as a tag, in every list (see *Filters as tags*). It writes into no list, so it needs no editing list |

`T t`, `T a` and `T g` ask which tags to bring: type one or a few (`tab` completes), or leave it
empty for all of them. Each of these is one step for `u` to undo.

### Making a list of tags

1. `space d` to open the lists panel, `n` to make a new list, say `otag-ball-lightning`, and
   `enter` to open it. If another list is being edited, press `e` until this one is (its border
   changes color, and the `T O` prompt names the list it adds to).
2. `T O`, type `ball-lightning` (`tab` completes) and press `enter`. Every card Scryfall Tagger
   tags `ball-lightning` goes in, tagged `otag-ball-lightning`.
3. `w` to commit.

Or from a search: `space f`, search `id:rbg otag:removal`, `w` to save the result as a local list,
`V` to select every card and `t` to tag them `removal`.

### Using it in a deck

1. Open your deck beside the list. While both are open, the deck's cards that are in the list count
   with its tags in the statistics, and the filters find them.
2. To have it count without opening it, press `t` on the list in the lists panel to pin it.
3. To write the tags into the deck, make the deck the editing list and press `T g`.

![Selecting cards in a search and tagging them together](screenshots/tagging.png)

## Scryfall Tagger tags

The [Scryfall Tagger](https://tagger.scryfall.com/) community has tagged a lot of cards.
Birds of Paradise, for instance, is tagged
[activated-ability](https://tagger.scryfall.com/tags/card/activated-ability),
[cycle-lea-slush-art](https://tagger.scryfall.com/tags/card/cycle-lea-slush-art),
[evasion](https://tagger.scryfall.com/tags/card/evasion),
[mana-dork](https://tagger.scryfall.com/tags/card/mana-dork),
[real-life-animal-name](https://tagger.scryfall.com/tags/card/real-life-animal-name) and
[type-errata-specific-bird](https://tagger.scryfall.com/tags/card/type-errata-specific-bird).
On Scryfall you can search for them with
[`otag:mana-dork`](https://scryfall.com/search?q=otag%3Amana-dork). It's fantastic work, and I use it
all the time when building decks.

What I was missing was a way to use these tags to organize a deck. Scryfall doesn't show the tags of
a single card. But Scryfall makes its data available for [download](https://scryfall.com/docs/api/bulk-data),
tags included. Once a week Tutor downloads the tags (about 6 MB: 4,560 tags on 36,000 cards) and turns
them around, so each card's tags can be looked up. That takes about 3 MB on disk.

The tags show up in three places:

- The info panel lists the tags of the highlighted card.
- The statistics have a Scryfall Tagger group. Tags are nested (`removal` holds `removal-creature`,
  `removal-artifact`, `sweeper` and so on), and `enter` opens a tag to show the ones under it.
  What a tag means shows under the highlighted one, where Tagger describes it (about a third of the
  tags have a description). `tab` on a Tagger tag lists the smallest tags instead: the ones Tagger
  gave the cards themselves, not the families above them, commonest first. `tab` again brings the
  tree back.
- A name too long for its column is cut, but the highlighted row shows the whole of it.
- In a search, `tab` after `otag:` completes the tag name.

There are two ways to turn Tagger tags into tags of your own on a local list.

With `T o`:

1. Make the list the editing list, and press `T o`.
2. Type the tag, `removal` (`tab` completes), and press `enter`.
3. The cards in your list that Tagger tags `removal` are tagged `otag-removal`. This is worked out
   from the downloaded tags, without asking Scryfall. `T O` adds every other card with the tag too.

From the statistics:

1. In your list, press `s` to open the statistics.
2. `ctrl+k` to the Scryfall Tagger group (it's the last group, one step up from the top), then
   `ctrl+j` to the tag you want.
3. `ctrl+a` to filter the list by it, and `s` to close the statistics.
4. `V` to select every card left, and `t` to tag them.
5. Type a name for the tag and press `enter`.

![The info panel showing a card's printing and its Tagger tags](screenshots/printing.png)

<!-- screenshot: deck with the Tagger group open in the statistics -->
<!-- recording: tagging a deck by otag -->

## The card

The info panel shows the highlighted card's oracle text, with keywords highlighted, its rulings and
its legalities.

`gx` shows the card as printed, in the printing your list holds. `H` and `L` step through older and
newer artworks, and the one you leave it on is remembered: that card opens on it from then on, in
every list and session, without changing any deck file. `f` turns a double-faced card over, and `K`
`J` scroll down to the price, tags and rulings. The picture follows the cursor, and `gx` again puts the card back. `gX` downloads the
pictures of every card in the list, so walking through it is instant. Pictures are drawn in the
terminal in kitty, Ghostty and WezTerm. In other terminals `gx` opens the card in your browser.

`F` filters the list by one of the card's tags. It highlights the first of the card's tags in the
info panel, your own, the global ones and Scryfall Tagger's, under the card's text or under its
picture in `gx`. `h` `l` move along them, and `a` `o` `n`
add the highlighted one to the list's filter with AND, OR or NOT (the same key again takes it out).
`esc` finishes. It's the same filter the statistics build, so they show it too.

![A Scryfall search with the info panel showing oracle text, rulings and legalities](screenshots/rulings-inline.png)

### Card history

`gv` on a card shows its printed text on every printing it has had, so you can see the errata and
the wording changes over the years. The text comes from [MTGJSON](https://mtgjson.com/), one file
per set, about 1.5 MB each. The sets you don't have yet download straight away, newest first, and the
history fills in as they arrive. Each set is kept, so a card reprinted in many sets is slow only the
first time.

![A card's text compared across its printings](screenshots/text-history.png)

## Comprehensive rules

Tutor downloads the comprehensive rules from Wizards of the Coast and parses them. Scryfall's lists
of keywords add the ones the rules don't name on their own, like Forestwalk and Plainscycling, which
are forms of landwalk and cycling. Together they highlight keywords in the oracle text, and each
keyword leads to its rule.

`space r` opens the rules panel. With a card highlighted, it lists the rules that card uses: its
keywords and the terms in its text. Scroll the list, and the info panel shows the full rule. `/`
searches all the rules.

`s` in the rules panel checks for a new version of the rules. When one is downloaded, Tutor keeps the
version it replaces, and `gv` shows what changed between them, rule by rule.

From the shell, `ttr rules <query>` searches the rules too.

![The rules a card uses, with the full rule in the info panel](screenshots/rules.png)

## Size and speed

Measured on my laptop (Intel i7-1355U, Linux):

- One 14 MB binary.
- It opens in about 30 ms, with the panels you left back on screen. Pinned tag lists add to that:
  with twelve of them, 21,000 cards in all, it's about 90 ms. Every card is loaded from disk behind
  that in about 60 ms, and a search among the panels runs as soon as they're in.
- A search over all 35,000 cards takes 1 to 15 ms, and loading the first 1,000 of them about 20 ms.
- A key press is drawn in about 13 ms.
- It uses about 100 MB of memory on start and about 130 MB with the decks panel open and those
  twelve tag lists pinned, and it stays there: every card's search data is about 30 MB, at most
  48 MB of card pictures are kept in memory (the rest are read from disk again when shown), and
  above 128 MB Go is told to hand back what it no longer uses. The weekly download peaks at 250 to
  300 MB for the few seconds it takes to sort.
- What it downloads is kept on disk: about 150 MB, mostly every card and printing (67 MB), rulings
  and printing lists, plus about 100 KB for each card picture you've looked at. `ttr cache` shows
  what's there.

Only pictures, cards newer than the last download, and `alt+enter` searches still wait on Scryfall,
which asks apps to send no more than ten requests and two searches a second. Tutor keeps to that.

## Install

Tutor is one binary, `ttr`, with nothing else to install. Git is needed for version control and
sync.

### Prebuilt binaries

Download the file for your machine from the [latest release](https://github.com/marbris/tutor/releases):

| Platform | File |
| --- | --- |
| Linux (x86-64) | `ttr-linux-amd64` |
| Linux (ARM64) | `ttr-linux-arm64` |
| macOS (Apple Silicon) | `ttr-darwin-arm64` |
| macOS (Intel) | `ttr-darwin-amd64` |

There is no Windows build.

Linux:

```bash
chmod +x ttr-linux-amd64
mv ttr-linux-amd64 ~/.local/bin/ttr   # ~/.local/bin needs to be on your PATH
```

macOS:

```bash
chmod +x ttr-darwin-arm64
xattr -d com.apple.quarantine ttr-darwin-arm64   # removes the "unidentified developer" block
mv ttr-darwin-arm64 /usr/local/bin/ttr
```

After that, `ttr upgrade` fetches the newest release, checks it against the release's
`SHA256SUMS`, and puts it in place of the `ttr` you ran. Use `sudo ttr upgrade` if that's in a
directory like `/usr/local/bin`. On macOS the `xattr` step is only needed the first time.

### In the application launcher

The first time it runs, `ttr` puts Tutor in your desktop's application launcher, so you can start it
like any other program. It opens a terminal running `ttr`. On Linux that's a `.desktop` file in
`~/.local/share/applications`, and on macOS `Tutor.app` in `~/Applications` (opened in Terminal).
It has no icon yet. `ttr launcher remove` takes it out, and it
stays out. `ttr launcher` puts it back.

### From source

Needs [Go 1.26+](https://go.dev/dl/).

```bash
git clone https://github.com/marbris/tutor.git
cd tutor
go build -o ttr .
ln -s "$(pwd)/ttr" ~/.local/bin/ttr
```

`make all` builds every platform into `dist/`.

## Command line

`ttr` on its own opens the panels you left, sorted and filtered the way they were. It also works
without the interface:

```bash
ttr 't:creature c:rw cmc<=3'          # open a search
ttr Isshin                            # one exact match prints the card in the terminal
ttr https://moxfield.com/decks/...    # open a Moxfield deck
```

Searches use the syntax under [Searching](#searching), a part of
[Scryfall's](https://scryfall.com/docs/syntax).

![ttr printing a card in the terminal](screenshots/quick-lookup.png)

The subcommands each have a `-h`:

```bash
ttr deck list                   # your lists
ttr deck new <name> [format]    # an empty deck
ttr deck import <id|url> [as]   # copy a Moxfield deck
ttr deck log <name>             # the git history of a list
ttr deck restore <name> <ref>   # bring back an earlier version
ttr deck dir                    # where your lists are on disk

ttr sync                        # push and pull your lists
ttr sync remote <url>           # connect a git remote
ttr sync status                 # what's ahead or behind
ttr sync off                    # disconnect (your lists are untouched)

ttr rules <query>               # search the comprehensive rules
ttr theme [name]                # list themes, or switch
ttr keys [--defaults]           # list the key bindings, or print them as a keys.json
ttr upgrade [-f]                # install the newest release from GitHub over this ttr
ttr uninstall                   # remove Tutor; asks about your settings and lists
ttr launcher [remove]           # put Tutor in the application launcher, or take it out
ttr init                        # write commented-out templates of every settings file
ttr cache                       # what's downloaded and how much room it takes
ttr cache clear [kind]          # delete it, all of it or one kind
```

## Goldfishing

`space g` deals a game of the list in front of you (or of the editing list): shuffled, seven
cards in hand, the commander in the command zone. It opens as a panel of its own, with the zones
under headings: hand, battlefield, command zone, the top of the library as far as you've looked,
graveyard and exile. The highlighted card is in the info panel as usual. It is solitaire, not a
rules engine: you move the cards, Tutor keeps track of where they are. The game is still there
the next time you start Tutor.

`+` and `-` put +1/+1 counters on a card, and `w` writes a note on it (`L4`, `stun`, a
commander's tax); they show on a line under the card and go when it changes zones. `v` picks
cards, and `a` on another card attaches them under it (an aura, equipment); `a` on an attached
card takes it off. With cards picked, `enter`, `t` and `m` act on all of them at once. `i` makes a
token: type its name and `tab` completes it from Scryfall's tokens; with nothing typed, `tab`
offers the tokens your deck's cards make, and `3 Treasure` makes three. The token list is
downloaded the first time you press `i` (about 1.5 MB, kept for a week). A token that leaves the
battlefield is gone.

`s` counts the game's cards outside the library: hand, battlefield, graveyard, exile and command
zone, as they stand after each move. Narrowing by a category (`ctrl+a`, `ctrl+o`, `ctrl+n`) shows
only those cards in the game; `b` or `esc` shows them all again. `space n` opens a second view of
the same game, with its own cursor and narrowing (one for the battlefield's creatures, say).
`gx` and `gv` work on the game's card as on any list. The zones sort like a list (`.` and `,`, the header names the sorts); the
library keeps its order.

## Keys

`?` shows the keys for wherever you are, along the bottom of each panel.

<details>
<summary><b>Full key reference</b></summary>

**Getting around**

| Key | Does |
| --- | --- |
| `h` `l` / `←` `→` | previous / next panel |
| `ctrl+h` `ctrl+l` | move the panel along the row |
| `j` `k` | down / up |
| `gg` `G` | first / last row |
| `K` `J` | scroll the info panel |
| `F` | filter by a tag of the highlighted card |
| `b` `B` | clear this list's filters / every list's filters |
| `space` | the menu |
| `?` | show the keys |
| `q` | quit |

**In a list of cards**

| Key | Does |
| --- | --- |
| `/` | filter as you type: plain words, or some of Scryfall's syntax (see *Filtering*) |
| `.` `>` | next / previous first sort |
| `,` `<` | next / previous second sort |
| `alt+.` `alt+,` | reverse the first / second sort |
| `space .` | sort every other list like this one, at the same place |
| `i` | edit the search; on your own list, add a card (`tab` completes its name) |
| `v` `V` | select one / select all |
| `a` `A` | add to the editing list, with the cards' tags / add and tag (see *Tagging*) |
| `x` | remove a copy from the editing list |
| `t` | tag the selection in the editing list (`tab` completes) |
| `T` `t` `a` `o` `O` `g` | tag the editing list from a whole list, Scryfall Tagger or the global tags |
| `T` `f` | keep the filter as a tag (see *Filters as tags*) |
| `c` | make the card the editing deck's commander |
| `u` | undo |
| `y` `p` | yank the selection / put it into this list |
| `s` `S` | statistics of this list / of the editing list |
| `gv` | the card's text history |
| `gx` `gX` | the card as printed / and download every picture in the list |
| `H` `L` | in the printing: older / newer artwork |
| `f` | in the printing: the other face |
| `w` `W` | commit, or save a search or Moxfield deck as your own (`W` opens it) |

**In the lists panel**

| Key | Does |
| --- | --- |
| `enter` | open a folder, or a list in a new panel to the left |
| `i` | follow a Moxfield user or deck |
| `n` `r` | new list / rename |
| `c` `C` | copy / copy with its considering list |
| `y` `x` `p` | yank / cut / put into this folder |
| `d` | delete; under `global tags`: unpin a list, or take out a filter kept as a tag |
| `t` | pin to the global tags, or unpin |
| `gv` | git history |
| `gx` | open a Moxfield deck on moxfield.com |
| `gm` | copy a list of yours to the clipboard, tags and all, to paste into Moxfield's import (also in an open list) |

Lists are grouped into folders by their path: renaming a list to `aggro/mono-red` moves it into
`aggro`.

**In a goldfish game**

| Key | Does |
| --- | --- |
| `enter` | play the card: to the battlefield, or an instant or sorcery to the graveyard |
| `t` `U` | tap or untap the card / untap everything |
| `m` | move the card: then `h` hand, `b` battlefield, `g` graveyard, `e` exile, `c` command zone, `t` top or `B` bottom of the library |
| `d` | draw a card |
| `n` | next turn: untap everything and draw |
| `r` | look at the next card of the library (scry: `r` `r`, then `m` `t` or `m` `B` each) |
| `M` | mulligan: a new seven (then put cards on the bottom with `m` `B`) |
| `+` `-` | a +1/+1 counter on the card, or one off (past none, -1/-1 counters) |
| `w` | write a note on the card (empty rubs it out) |
| `v` | pick the card; `enter`, `t`, `m`, `+`, `-` and `w` then act on the picks |
| `a` | attach the picks under the card; on an attached card, take it off |
| `i` | make a token (`tab` completes its name; `3 Treasure` makes three) |
| `.` `>` `,` `<` | sort each zone (not the library), as in a list; `alt+.` `alt+,` reverse |
| `s` | statistics of the cards outside the library |
| `space n` | a second view of the same game |
| `u` | undo |
| `R` | start over |

**The editing list and panels**

| Key | Does |
| --- | --- |
| `e` `E` | choose the editing list |
| `gd` | jump to the editing list |
| `space f` `space d` `space r` | new search / lists / rules panel |
| `space g` | a goldfish game of this list |
| `space n` | copy this panel |
| `space x` `space o` | close this panel / close the others |
| `space c` | the settings |
| `space u` | bring back the last closed panel |
| `space w` | commit every list with changes |
| `space s` | sync with the git remote |
| `space t` | this list lends its tags to the global tags, or stops |
| `space .` | sort every other list like this one, at the same place |

</details>

## Settings

`space c` opens the settings panel:

- **tutor**: the version you're running. `enter` checks GitHub for a newer release, and `enter`
  again installs it, as `ttr upgrade` does. The new version starts the next time you run Tutor.
- **appearance**: the theme. `enter` drops down every theme, and each one goes on as you move to it.
  `enter` keeps it, `esc` puts the old one back.
- **sync**: the git remote your lists mirror to. `enter` sets it, `d` disconnects. Under it,
  *link windows*: on, every Tutor you have open in another terminal edits the same list, and `e`
  `E` in any of them choose it for all. Each keeps its own panels, cursor and statistics, and only
  the one whose window you're in shows its focused panel and cursor.
- **downloads**: the files Tutor keeps from Scryfall: every card and printing, the Tagger tags, every
  card's rulings, and its lists of keywords, types and card names. Each has its size, and `enter`
  turns it off or on. Off, Tutor does without it: searches go to Scryfall, and rulings are fetched a
  card at a time, for instance.
- **cache**: what's downloaded, by kind, and how much room each takes. `d` clears one. Everything
  there can be downloaded again.

`r` on a download or a kind in the cache fetches it again. Every card, the Tagger tags, rulings, catalogs,
tokens, comprehensive rules and the decks of people you follow download again at once. Pictures, printings
and printed texts are fetched again one by one, the next time each is shown. Card data is fetched
again for the open lists now and for the others when they open.

The rest is in files. `ttr init` writes every settings file with the defaults commented out. They change nothing until you
uncomment a line.

- `~/.config/ttr/keys.json`: rebind any key. `ttr keys --defaults` prints the whole keymap. A clash
  is reported on start, and that scope keeps its defaults until it's fixed.
- `~/.config/ttr/config.json`: which sorts `.` and `,` step through, in what order, and which way
  each one starts; and `otag_prefix`, what `T o` and `T O` put in front of a Scryfall Tagger tag
  (`otag-` unless you change it, `""` for nothing).
- Themes: `ttr theme` lists them, and `ttr theme <name>` switches (or the settings panel). Dark: gruvbox, nord, tokyonight,
  dracula, catppuccin-mocha. Light: gruvbox-light, catppuccin-latte. `terminal`, the default, uses your
  terminal's own colors and background. Any other theme sets the terminal's background to its own
  while ttr runs, so the edges match, and puts it back on quit. `ttr theme edit <name>` copies one into
  `~/.config/ttr/themes/` to change. A theme is fourteen palette colors (backgrounds, text, hues).
  Every role (borders, mana, rarity) follows from those, and you can point any role elsewhere.
  `"transparent": true` leaves the background to your terminal.

Settings files may have `//` comments.

## Where your files live

| | Holds | Linux | macOS |
| --- | --- | --- | --- |
| **Data** | your lists (back this up) | `~/.local/share/ttr` | `~/Library/Application Support/ttr` |
| **Config** | settings, keys, themes | `~/.config/ttr` | `~/Library/Application Support/ttr` |
| **State** | session, search history | `~/.local/state/ttr` | `~/Library/Application Support/ttr` |
| **Cache** | downloaded card data, pictures, rules | `~/.cache/ttr` | `~/Library/Caches/ttr` |

`TTR_DECKS_DIR` keeps your lists somewhere else. Tutor used to be called scry; files from then are
moved to these directories on the first run.

`ttr uninstall` removes the program, its launcher, the cache and the state. It then asks whether to
remove your settings and your lists too, each separately, and the answer is no unless you type yes.

## Credits

Tutor is built on other people's free data:

- [Scryfall](https://scryfall.com/): card data, pictures and search, through its [API](https://scryfall.com/docs/api).
- The [Scryfall Tagger](https://tagger.scryfall.com/) community: the oracle tags.
- [Moxfield](https://moxfield.com/): public decks.
- [MTGJSON](https://mtgjson.com/): the printed text of every printing.
- [EDHREC](https://edhrec.com/): Commander play rankings, the default search order.
- Wizards of the Coast: the [comprehensive rules](https://magic.wizards.com/en/rules).

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles)
and [Lip Gloss](https://github.com/charmbracelet/lipgloss) from [Charm](https://charm.sh/).

## License

MIT, see [LICENSE](LICENSE).

*Magic: The Gathering is © Wizards of the Coast. Tutor is an unofficial fan project, not produced by,
endorsed by or affiliated with Wizards of the Coast.*

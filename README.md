<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="screenshots/logo-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="screenshots/logo-light.svg">
  <img alt="Tutor" src="screenshots/logo-dark.svg" width="528">
</picture>

**Build Magic: The Gathering decks in the terminal.**

![License: MIT](https://img.shields.io/badge/license-MIT-green)
![Platform: Linux · macOS](https://img.shields.io/badge/platform-Linux%20%C2%B7%20macOS-blue)
![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)

![A deck and its considering list filtered by a tag, the statistics, and the card as printed, side by side](screenshots/hero.png)

</div>

Tutor is a deck-building tool for Magic: The Gathering, made for Commander. It runs in the
terminal, it's driven by the keyboard, and the command is `ttr`.

I search for cards on Scryfall and build decks on Moxfield, and I'm grateful to the people who make
them. But working between two web interfaces is a headache, so I made my own deck builder. Here are
my favorite things about it:

- **Search and deck side by side.** Every card and printing is on your machine, so a search takes
  milliseconds and works offline. `a` puts the highlighted card in the deck, from any panel.
- **Scryfall Tagger's tags on every card**, and your deck counted by them.
- **Tags that work for you.** Tag hundreds of cards at once, let a list (your collection, say) lend
  its tags to every deck, and keep a filter as a tag that follows your edits.
- **Statistics that filter.** Pick *creature* AND NOT *already-own*, and the deck narrows to those
  cards with the counts redrawn for them.
- **Every version kept.** Each deck is a plain text file in git. Bring back any version, and sync to
  any git host.
- **The card as printed**, its older artworks and its text over the years, the comprehensive rules
  it uses, and a goldfish game to test the deck.
- Keyboard only, one 14 MB binary, and your own theme colors.

**Contents:** [Why I made it](#why-i-made-it) · [A tour](#a-tour-one-deck-start-to-finish) ·
[Install](#install) · [How it works](#how-it-works) · [Command line](#command-line) ·
[Keys](#keys) · [Settings](#settings) · [Size and speed](#size-and-speed) ·
[Where your files live](#where-your-files-live)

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

With Tutor, the search and the deck sit side by side in one window. The cards already know their
Scryfall Tagger tags, so I don't tag removal by hand. My own tags go on many cards at once. And the
statistics answer the questions Moxfield couldn't: open them, pick *creature* AND *ramp*, and the
deck narrows to those cards.

## A tour: one deck, start to finish

These videos follow one deck from start to finish, each picking up where the last one left off: Wizards of
the Coast's *Draconic Domination* precon (The Ur-Dragon), copied from Moxfield, improved, tagged and
played. The keys pressed are shown under the picture.

### 1. Copy a deck from Moxfield

![From the splash screen, following WizardsOfTheCoast on Moxfield, finding the Ur-Dragon precon and copying it](https://raw.githubusercontent.com/marbris/tutor-media/2d4ec7bd6688002ea1342671ad5727c285d40142/seq-01-moxfield.gif)

`space d` opens the lists panel. `i` follows a Moxfield user, here WizardsOfTheCoast and their
2,187 public decks (Moxfield takes a minute to list that many, cut from the video). `/` finds the
precon among them, `c` makes a local copy, `r` renames it, and `enter` opens it in a panel of its
own.

### 2. Search beside the deck

![A dragon search beside the deck, both sorted alike, three cards swapped and committed](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-02-build.gif)

`space f` opens a search: `t:dragon o:dragon`, every dragon that cares about dragons. `.` steps the
first sort to *inclusion*, which puts the cards already in the deck on top, and `,` makes EDHREC rank
the second sort. `space .` sorts the deck the same way. Then `a` adds the three most-played dragons
the deck is missing, `x` takes out the three least-played it has, both without leaving the search, and
`space w` commits.

### 3. Tag the cards you own

![The collection tagged already-own and pinned, then the owned cards found in the deck](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-03-owned.gif)

The collection is a list too. `e` makes it the **editing list**, the one that `a`, `x` and `t`
change. `V` selects all 500 cards, and `t` tags them `already-own`. `t` in the lists panel **pins**
the collection to the global tags, so its tags count in every list, even when it isn't open. Back in
the deck, `/tag:already-own` finds the 29 cards you already have, though the deck itself was never
tagged.

### 4. Tags only you can give

![Three finishers tagged wincon and Fractured Identity tagged gang-will-hate-this](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-04-wincon.gif)

Some things no search can find: which cards win the game, or which one your playgroup will hate.
`/tempest or valkas or utvara` brings up three finishers, `V` selects them, and `t wincon` tags
them. `esc` drops the selection. Then `/fractured` and `t gang-will-hate-this` on Fractured
Identity, and `space w` commits. Tags like these are written into the deck file. For anything a
search *can* say, like "costs $5 or more", a [filter kept as a tag](#filters-as-tags) is better,
because it stays right as the deck changes.

### 5. Scryfall Tagger's tags

![The statistics: types and Scryfall Tagger's spot-removal and sweeper kept with the tags](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-05-tagger.gif)

`s` opens the statistics: bars for your tags, card types, colors, mana values and more. `ctrl+t` on
*Land* and *Creature* puts them among the tags. In the Scryfall Tagger group, `removal` opens into
the tags under it. `ctrl+a` filters the deck by `spot-removal`, and `ctrl+t` keeps it with the tags.
The same again for `sweeper`.

### 6. A filter kept as a tag

![A ramp filter kept as the tag real-ramp, searched across every card, and a rock swapped in](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-06-real-ramp.gif)

Tagger's `ramp` includes lands and Treasure makers. The `/` filter
`otag:ramp -t:land -o:treasure -o:gold mv<5` leaves the mana rocks and the land searches, and `T f`
keeps it as the tag `real-ramp`. It counts in every list and follows your edits. `ctag:real-ramp`
works in `/` and in a search, so `space f ctag:real-ramp` finds every card in Magic that fits. `a`
adds Arcane Signet from there, `x` cuts Darksteel Ingot, and `space w` commits.

### 7. The statistics as a filter

![Creatures not yet owned, then the odds of drawing real-ramp in the opening hand](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-07-stats.gif)

`ctrl+a` on *Creature*, then `ctrl+n` on *already-own*: the creatures you still need to get.
`ctrl+b` clears the filter. `ctrl+p` on `real-ramp` shows the odds of at least one in the opening
seven, and again for at least two.

### 8. The card as printed

![Sol Ring as printed, its older artworks, and its text over the years](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-08-card.gif)

`gx` shows Sol Ring as printed, in the terminal. `H` and `L` step through older and newer artworks.
`gv` shows its printed text on every printing, so the errata and wording changes over the years are
side by side.

### 9. The comprehensive rules

![The rules The Ur-Dragon uses, a search of the rules for commander tax, and what the last update changed](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-09-rules.gif)

`space r` on The Ur-Dragon lists the rules it uses, with the full rule beside each. `i` searches
the rules from there: `commander tax`. `s` checks Wizards of the Coast for a newer version of the
rules, and `gv` shows what the last update changed, rule by rule.

### 10. Goldfish

![A goldfish game: playing, the next turn, tapping, counters, a token, undo](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-10-goldfish.gif)

`space g` deals a game: shuffled, seven in hand, the Ur-Dragon in the command zone. `enter` plays a
card, `n` untaps and draws, `t` taps, `+` adds +1/+1 counters, `m g` moves a card to the graveyard,
`i treasure` makes a token, `r` turns the top of the library face up, and `u` undoes.

### 11. Every version kept

![The deck's versions, one per step of the tour, with each one's changes](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-11-history.gif)

`gv` on the deck in the lists panel: every commit of the tour, newest first, with what each one
changed. `r` would bring any of them back.

### 12. The settings

![The settings: the theme changed to Dracula, the git remote, and card pictures filling the cache as gx and gX fetch them](https://raw.githubusercontent.com/marbris/tutor-media/6e2a633bdb5ad6781fa6455298b4cbba2b5da5fd/seq-12-settings.gif)

`space c` opens the settings. The theme drops down and each one goes on as you move to it:
Dracula. The git remote is where `space s` syncs your decks. In the cache, *card pictures* is
empty, and grows as `gx` shows each card and as `gX` downloads every card's picture at once.

## Install

Tutor is one binary, `ttr`, with nothing else to install. Git is needed for version control and
sync.

### Homebrew (macOS and Linux)

```bash
brew install marbris/tap/ttr
```

`brew upgrade ttr` updates it.

### Arch Linux (AUR)

```bash
yay -S ttr      # or any AUR helper, or makepkg -si in a clone of aur.archlinux.org/ttr.git
```

Your AUR helper updates it with the rest of the system.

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
directory like `/usr/local/bin`. On macOS the `xattr` step is only needed the first time. A `ttr`
from Homebrew or the AUR leaves upgrading to them, and `ttr upgrade` says which command does it.

Card pictures are drawn in kitty, Ghostty and WezTerm. In other terminals `gx` opens the card in
your browser, and everything else works the same.

### In the application launcher

The first time it runs, `ttr` puts Tutor in your desktop's application launcher. It opens a
terminal running `ttr`. On Linux that's a `.desktop` file in `~/.local/share/applications`, and on
macOS `Tutor.app` in `~/Applications` (opened in Terminal). It has no icon yet.
`ttr launcher remove` takes it out, and it stays out. `ttr launcher` puts it back. The AUR
package installs a launcher for everyone, so `ttr` doesn't make its own there.

### From source

Needs [Go 1.26+](https://go.dev/dl/).

```bash
git clone https://github.com/marbris/tutor.git
cd tutor
go build -o ttr .
ln -s "$(pwd)/ttr" ~/.local/bin/ttr
```

`make all` builds every platform into `dist/`.

## How it works

### Panels and the editing list

Tutor is a row of panels, with an info panel on the right that describes whatever is highlighted.
`h` `l` (or the arrow keys) move between panels, `j` `k` move within one, and `ctrl+h` `ctrl+l`
move a panel along the row.

| Keys | Opens |
| --- | --- |
| `space d` | your lists: local decks, what you follow (under `remote`), the global tags |
| `space f` | a search. `tab` in its bar turns it into a lists or rules panel |
| `space r` | the comprehensive rules |
| `space g` | a goldfish game of the list |
| `space n` | a copy of this panel, to sort or filter another way. Two panels on one deck of yours share its cards, edits and undo |
| `space x` `space o` `space u` | close this panel / close the others / bring back the last one closed |
| `space c` | the settings: version and upgrade, theme, git remote, downloads, cache |

One of your local lists is the **editing list**. It has its own border color, and `e` `E` choose
which one it is (`gd` jumps to it). `a` adds the highlighted card to it and `x` removes a copy,
from whichever panel you're in. A card brought in from another of your lists comes with its tags; if
the editing list already has it, it only takes the tags, and `a` gives another copy only in the
editing list itself. Cards already in the editing list are marked in the other panels. `c` makes a
card the commander, `u` undoes, and `i` on your own list adds a card by name.

`?` shows the keys for wherever you are, along the bottom of each panel. `space` shows the menu,
`esc` backs out one step at a time, and `q` quits. The next time you start Tutor, the panels are
back as you left them.

### Searching

Tutor downloads every card and every English printing from Scryfall once a week (about 80 MB,
67 MB kept on disk) and searches them on your machine, so a search needs no connection. It takes a
part of Scryfall's syntax, and plain words match the card's name, as they do on Scryfall:

```
t:creature  o:"draw a card"  mv<=3  pow>=4  c:rg  id:gruul  r>=rare  usd<5
f:commander  kw:flying  set:mh3  otag:ramp  is:commander  !"sol ring"
-t:land  (t:instant or t:sorcery)  ctag:real-ramp
```

- `set:` and `r:` match any printing of a card. `is:commander` is what can be your commander: a
  legendary creature, a Background, a legendary Vehicle or Spacecraft with power, or a card that
  says so.
- `ctag:` uses a filter you kept as a tag (see [Filters as tags](#filters-as-tags)), searched as the
  filter it keeps. A tag kept with statistics categories can't be searched, and is named along the
  bottom.
- A word Tutor doesn't know, like `a:"rk post"` or `year>2020`, is named along the bottom, and the
  rest of the query still runs.
- `tab` after `otag:` or `ctag:` completes the name. `up` and `down` go through earlier queries.
- `ctrl+o` and `ctrl+r` choose the order (EDHREC rank unless you change it), and the first 1,000
  cards are kept (`search_limit` in the settings file); when more matched, the header says how many
  and which order chose them.
- `alt+enter` sends the query to Scryfall instead.

Until the first download has landed, or with it turned off in the settings, searches go to
Scryfall. A card newer than the last download is still found when a deck names it.

### Filtering and sorting

`/` narrows the list in front of you as you type, and `space /` narrows every list on screen at once.
Plain words match the name, the text, the type line and the tags. It takes the same syntax as a
search (`ctag:`, a filter kept as a tag, included), plus `tag:` for your own tags (the global ones
included), which only a list has. `esc` clears this list's filters a step at a time, `space b` every
list's.

Every list has two sorts. `.` cycles the first one, which fills the column on the right: mana value,
color, type, power, toughness, EDHREC rank, price, rarity, inclusion, name (and the order the cards
came in). `,` cycles the second one,
which breaks ties and colors the names. Sorted by mana value and then by type, the curve reads from
top to bottom with the creatures at each cost together. `>` and `<` go back a step, and `alt+.`
`alt+,` reverse them. *Inclusion* puts the cards already in your editing list first, then the ones in
another list on screen, then the rest.

`space .` sorts every other list on screen the way this one is sorted, and takes each to the same
place: on a 1-mana creature, sorted by mana value and then type, every list scrolls to its first
1-mana creature (or to what would come after one).

### Tags

Tags are written at the end of a card's line in the list file:
`1 Lightning Bolt (2xm) 141 [removal, burn]`. `gm` copies a list to the clipboard in Moxfield's
import format, with the tags as Moxfield writes them (`#removal #burn`), so it pastes into Moxfield
tags and all.

There are four kinds, and they all show together: in the info panel, the statistics, `/` and
`tag:`, and tag completion.

- **Your tags**, on the cards of one list. `t` tags the highlighted card or the ones selected with
  `v` (`V` selects all): `wincon combo` adds two, `-combo` takes one off, `tab` completes.
- **Global tags**: every list open on screen lends its tags to the others. If your collection says
  Sol Ring is `already-own`, Sol Ring counts as `already-own` in every open list. `t` in the lists panel **pins** a
  list, so it lends even when it isn't open, and `space t` on an open list stops it lending (and
  starts it again). Pinned lists show under `global tags` in the lists panel, where `d` unpins one.
  Global tags are never written into a list unless you ask (`T g`). In the statistics, a tag that
  only another list gives is drawn in its own color.
- **Filters as tags** (below).
- **Scryfall Tagger tags** (below).

Every tagging key changes the **editing list**; the list in front of you only says which cards. `T`
works on a whole list: the cards selected with `v`, or every card showing, so filter first to bring
only some.

| Keys | Does |
| --- | --- |
| `t` | tag the cards in the editing list |
| `a` | add the cards, with their tags. A card the editing list has only takes the tags |
| `A` | the same, and tag them too (the last tag is filled in, so `A enter` repeats it) |
| `T t` | this list's tags onto the editing list, for the cards it has |
| `T a` | the same, and the cards it doesn't have are added with their tags |
| `T o` | a Scryfall Tagger tag, as `otag-…`, on the editing list's cards that have it |
| `T O` | the same, and every other card with that tag is added |
| `T g` | the global tags, written into the editing list |
| `T X` | clear every tag from the editing list's copies of this list's cards (or the `v` picks) |
| `T r` | rename a tag on every card of the editing list: type `old/new` |
| `T f` | keep this list's filter as a tag (it writes into no list, so it needs no editing list) |

`T t`, `T a` and `T g` ask which tags to bring: type one or a few, or leave it empty for all of them.
Each of these is one step for `u` to undo.

A list kept only for its tags is handy to pin: your collection tagged `already-own`, as in the tour,
or the cards your playgroup has banned at the table, tagged `house-banned`. Pinned, it marks those
cards in every deck you build.

#### Filters as tags

A filter you use often can be kept as a tag. Filter a list with `/`, the statistics or both, press
`T f` and give it a name. It then sits among the tags in every list, in a color of its own, counting
the cards the filter keeps, and it follows your edits as you make them. `F`, the statistics,
`ctag:` in `/` and `ctag:` in a search all use it like any other tag (one filter kept as a tag can
use another). Keeping a filter under a name you've used replaces it. Every one is listed in the
`global tags` folder of the lists panel, with its filter in the info panel; `d` there, or `ctrl+t` on
its row in the statistics, takes it out. Nothing is written into your lists.

`ctrl+t` on any category in the statistics keeps that one category as a tag the same way, named as a
search would write it: *Red* becomes `c:r`, *Human* `t:human`, mana value *3* `mv=3`.

#### Scryfall Tagger tags

The [Scryfall Tagger](https://tagger.scryfall.com/) community has tagged a lot of cards.
Birds of Paradise, for instance, is tagged
[activated-ability](https://tagger.scryfall.com/tags/card/activated-ability),
[evasion](https://tagger.scryfall.com/tags/card/evasion),
[mana-dork](https://tagger.scryfall.com/tags/card/mana-dork) and
[real-life-animal-name](https://tagger.scryfall.com/tags/card/real-life-animal-name), among others.
On Scryfall you can search for them with
[`otag:mana-dork`](https://scryfall.com/search?q=otag%3Amana-dork). It's fantastic work, and I use it
all the time when building decks.

What I was missing was a way to use these tags to organize a deck. Scryfall doesn't show the tags of
a single card, but it makes its data available for [download](https://scryfall.com/docs/api/bulk-data),
tags included. Once a week Tutor downloads the tags (about 6 MB: 4,560 tags on 36,000 cards) and turns
them around, so each card's tags can be looked up.

- The info panel lists the tags of the highlighted card.
- The statistics have a Scryfall Tagger group. Tags are nested (`removal` holds `spot-removal`,
  `sweeper` and so on), and `enter` opens a tag to show the ones under it. What a tag means shows
  under the highlighted one, where Tagger describes it. `ctrl+s` (by size) lists the smallest tags
  instead, the ones Tagger gave the cards themselves, commonest first; `ctrl+s` again brings the tree
  back.
- `ctrl+t` on a Tagger tag shows it among your tags, as the filter `otag:…`.
- `T o` writes a Tagger tag into the editing list as a tag of its own, `otag-…`.

### Statistics

`s` opens the statistics of the list as a column of their own, left of the card (`S` opens the
editing list's). They show bars for your tags, card types, colors, mana values (X spells get a row
of their own), rarity, price, and last the Scryfall Tagger tags. Each group starts folded to its
heading, and `enter` opens it; a card type opens into its subtypes. Build a filter from the rows, and
the list and the bars narrow to the cards that match. Each group's biggest row, as filtered, is a full
bar, so the rest read against it.

| Key | Does |
| --- | --- |
| `ctrl+j` `ctrl+k` | walk through the rows |
| `enter` | open or fold a group or a nested row |
| `ctrl+a` `ctrl+o` `ctrl+n` | add AND / OR / AND NOT *row* to the filter. On a row already in it, switch it to that join; the same key twice takes it out |
| `ctrl+x` | take *row* out of the filter |
| `ctrl+b` | clear the filter |
| `ctrl+p` | the odds of at least one card from each row in your opening seven; again for two, three, four |
| `ctrl+t` | show the row among your tags, or take it out |
| `ctrl+s` | every group by size, biggest first, without the rows the filter has emptied (Scryfall Tagger: its smallest tags) · or by name, with them at zero (Tagger: its tree). The title says which |
| `ctrl+/` | narrow the tag rows (yours, the computed ones, Scryfall Tagger's) to a part of a name |
| `s` | close the statistics |

The list keeps its own keys while they're open: `j` `k` move through the cards, `a` `x` add and
remove, `h` `l` move between lists, `e` `E` change the editing list, and `J` `K` scroll the card.
For example, `ctrl+a` on *creature*, `ctrl+o` on *artifact* and `ctrl+n` on *ramp* filters the list
to `(creature OR artifact) AND NOT ramp`.

`F` builds the same filter from the card instead: it highlights the first of the card's tags in the
info panel, `h` `l` move along them, and `a` `o` `n` add the highlighted one with AND, OR or NOT.

### The card

The info panel shows the highlighted card's oracle text, with keywords highlighted, its tags, price,
rulings and legalities. `J` `K` scroll it.

`gx` shows the card as printed, in the printing your list holds. `H` and `L` step through older and
newer artworks, and the one you leave it on is remembered for that card in every list, without
changing any deck file. `f` turns a double-faced card over. The picture follows the cursor, and `gx`
again puts the card back. `gX` downloads the pictures of every card in the list, so walking through
it is instant.

`gv` on a card shows its printed text on every printing it has had. The text comes from
[MTGJSON](https://mtgjson.com/), one file per set, about 1.5 MB each. The sets you don't have yet
download newest first, and the history fills in as they arrive.

### Comprehensive rules

Tutor downloads the comprehensive rules from Wizards of the Coast and parses them. Scryfall's lists
of keywords add the ones the rules don't name on their own, like Forestwalk and Plainscycling.
Together they highlight keywords in the oracle text, and each keyword leads to its rule.

`space r` lists the rules the highlighted card uses: its keywords and the terms in its text, with
the full rule in the info panel. `i` there searches all the rules. `s` in the rules panel checks for a new
version; Tutor keeps the version it replaces, and `gv` shows what changed, rule by rule. From the
shell, `ttr rules <query>` searches them too.

### Goldfishing

`space g` deals a game of the list in front of you (or of the editing list): shuffled, seven cards in
hand, the commander in the command zone. It's a panel of its own, with the zones under headings:
hand, battlefield, command zone, the top of the library as far as you've looked, graveyard and exile.
It is solitaire, not a rules engine: you move the cards, Tutor keeps track of where they are. The
game is still there the next time you start Tutor.

- `+` and `-` put +1/+1 counters on a card, and `w` writes a note on it (`L4`, `stun`); they go when
  it changes zones.
- `v` picks cards, and `a` on another card attaches them under it (an aura, equipment). With cards
  picked, `enter`, `t` and `m` act on all of them.
- `i` makes a token: `tab` completes its name from Scryfall's tokens, and with nothing typed offers
  the tokens your deck's cards make. `3 Treasure` makes three.
- `s` counts the game's cards outside the library, and filters them like a list's statistics.
  `space n` opens a second view of the same game. `.` and `,` sort the zones (the library keeps its
  order).

### Git and sync

Your whole library is a git repository. Edits are written to the file as you make them, so nothing is
lost if you forget to commit. `w` commits the list in front of you, and `space w` every list with
changes. `gv` on a list in the lists panel shows its versions, with each one's diff; `r` brings one
back, `c` makes a copy of it.

To sync, make an empty **private** repository on any git host (GitHub, Codeberg, GitLab, your own
server) and connect it once: in the settings (`space c`), `enter` on *git remote*, or from the shell:

```bash
ttr sync remote git@github.com:you/mtg-decks.git
```

After that, `space s` (or `ttr sync`) pushes your library and pulls in what you changed on another
machine. If the same list was changed in two places, git reports a conflict for you to resolve. It
never overwrites one side silently.

**Public decks** go to a second repository, a **public** one, which anyone can read on the web:

```bash
ttr sync public git@github.com:you/mtg-decks-public.git
```

(or set it as **public remote** in the settings, `space c`, under the git remote)

`P` in the lists panel makes a deck public: a folder with everything in it (its lists and its
primer), or a list at the top level on its own. `P` on a list in a folder makes its folder public.
Public folders say so in the lists panel, and a public top-level list has a `P` where a local one has
an `L`. Each `space s` then copies the public decks into the public repository, a folder each with a
README listing them, and pushes it. `P` again makes one private, and the next sync takes it out.
Which decks are public is kept with your lists, so it follows them to another machine.

You can have Tutor open in several terminals at once. An edit to a list in one shows in the others
within a second, and edits to the same list from two of them are merged card by card; if both
changed the same card, the later edit wins. The same goes for a list edited in a text editor while
Tutor has it open.

### Primers

A primer says how to play a deck, in Markdown. A folder is one deck's home (the list, its
considering list, a development copy), so its primer is `primer.md` in the folder; a list at the top
level keeps one beside it, under its own name (`belakor.md`). The info panel draws the highlighted
list's or folder's primer under a line of facts about it: headings, lists, quotes, bold and italic,
code and links. `m` in the lists panel opens the primer in your editor (`$VISUAL` or `$EDITOR`, `vi`
without either), making it if there isn't one, and commits it when you close the editor.

### Moxfield

`i` in the lists panel follows a Moxfield user (or opens a deck URL). Their public decks stay under
the `remote` folder, and `/` finds one among them. `enter` opens a deck in a panel to the left,
`c` makes a local copy of the main deck, and `C` copies the whole deck as a folder of yours: the
main list, the considering list and the sideboard as lists of their own, and the deck's description
as its primer. `gx` opens it on moxfield.com. Opening a user's folder asks Moxfield for their decks again, so a deck they
made since shows up. A user with thousands of decks takes a minute or so, because Moxfield asks
apps to slow down; Tutor says so while it waits.

### Following public decks in git

`i` in the lists panel also takes the URL of a git repository of decks, such as a friend's public
decks (see [Git and sync](#git-and-sync)) or any repository of `.list` files. It shows under
`remote` as a folder of its decks; a deck is a folder in the repository, and opens to its lists,
with its primer in the info panel. `enter` on a list looks at it, read-only. `f` follows a deck on
its own: it moves up to the top of `remote` and is kept in step with the repository, which Tutor
fetches again each time the lists panel opens. `c` copies a list (or a deck's main list) into your
lists, and `C` the whole deck, primer and all, as a folder of yours that you can change. `d`
unfollows a deck or the repository.

## Command line

`ttr` on its own opens the panels you left. It also works without the interface:

```bash
ttr 't:creature c:rw mv<=3'           # open a search
ttr Isshin                            # one exact match prints the card in the terminal
ttr https://moxfield.com/decks/...    # open a Moxfield deck
```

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
ttr sync public <url>           # where public decks go (P in the lists panel)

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

## Keys

Bare keys act on what's in the focused panel; `space` acts on the panels themselves; `g` jumps; a
capital letter is the same thing, plus (`W` saves and opens, `A` adds and tags) or the info panel
(`J` `K` `H` `L` `F`). `?` shows the keys for wherever you are, and any key can be rebound (see
[Settings](#settings)).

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
| `esc` | back out one step (clears the filters, one at a time) |
| `space` | the menu |
| `?` | show the keys |
| `q` | quit |

**In a list of cards**

| Key | Does |
| --- | --- |
| `/` | filter this list as you type |
| `.` `>` | next / previous first sort |
| `,` `<` | next / previous second sort |
| `alt+.` `alt+,` | reverse the first / second sort |
| `i` | edit the search; on your own list, add a card (`tab` completes its name) |
| `v` `V` | select one / select all |
| `a` `A` | add to the editing list, with the cards' tags / add and tag |
| `x` | remove a copy from the editing list |
| `t` | tag the selection in the editing list (`tab` completes) |
| `T` then `t` `a` `o` `O` `g` `X` `r` | tags of a whole list, Scryfall Tagger or the global tags (see *Tags*) |
| `T f` | keep the filter as a tag |
| `c` | make the card the editing deck's commander |
| `u` | undo |
| `y` `p` | yank the selection / put it into this list |
| `s` `S` | statistics of this list / of the editing list |
| `gv` | the card's text history |
| `gx` `gX` | the card as printed / and download every picture in the list |
| `H` `L` | in the printing: older / newer artwork |
| `f` | in the printing: the other face |
| `w` `W` | commit, or save a search or Moxfield deck as your own (`W` opens it) |
| `gm` | copy the list to the clipboard for Moxfield's import |

**In the search bar**

| Key | Does |
| --- | --- |
| `enter` `alt+enter` | search the cards on disk / ask Scryfall |
| `tab` `shift+tab` | complete an `otag:` or `ctag:` name; otherwise make the panel a search, lists or rules panel |
| `up` `down` | earlier queries |
| `ctrl+o` `ctrl+r` | the order / its direction |

**In the lists panel**

| Key | Does |
| --- | --- |
| `enter` | open a folder, or a list in a new panel to the left |
| `i` | follow a Moxfield user or deck, or a git repository of decks |
| `f` | follow a deck of a followed git repository on its own, or stop |
| `/` `.` | filter / sort the lists |
| `n` `r` | new list / rename (renaming to `aggro/mono-red` moves it into the folder `aggro`) |
| `c` `C` | copy / on a Moxfield deck: copy the whole deck (lists and primer) as a folder |
| `P` | make the folder (or a top-level list) public, or private again |
| `y` `x` `p` | yank / cut / put into this folder |
| `d` | delete; under `global tags`: unpin a list, or take out a filter kept as a tag |
| `t` | pin to the global tags, or unpin |
| `m` | write or edit the primer of a list or folder, in your editor |
| `gv` | the list's versions: `r` bring one back, `c` copy it, `/` filter them |
| `gx` | open a Moxfield deck on moxfield.com |
| `gm` | copy a list of yours to the clipboard, tags and all, for Moxfield's import |

**In the statistics**: see [Statistics](#statistics).

**In a goldfish game**

| Key | Does |
| --- | --- |
| `enter` | play the card: to the battlefield, or an instant or sorcery to the graveyard |
| `t` `U` | tap or untap the card / untap everything |
| `m` | move the card: then `h` hand, `b` battlefield, `g` graveyard, `e` exile, `c` command zone, `t` top or `B` bottom of the library |
| `d` | draw a card |
| `n` | next turn: untap everything and draw |
| `r` | look at the next card of the library (scry: `r` `r`, then `m t` or `m B` each) |
| `M` | mulligan: a new seven (then put cards on the bottom with `m B`) |
| `+` `-` | a +1/+1 counter on the card, or one off (past none, -1/-1 counters) |
| `w` | write a note on the card (empty rubs it out) |
| `v` | pick the card; `enter`, `t`, `m`, `+`, `-` and `w` then act on the picks |
| `a` | attach the picks under the card; on an attached card, take it off |
| `i` | make a token (`tab` completes its name; `3 Treasure` makes three) |
| `.` `>` `,` `<` | sort each zone (not the library); `alt+.` `alt+,` reverse |
| `s` | statistics of the cards outside the library |
| `u` | undo |
| `R` | start over |

**Panels (`space` then…)**

| Key | Does |
| --- | --- |
| `f` `d` `r` | new search / lists / rules panel |
| `g` | a goldfish game of this list |
| `n` | copy this panel |
| `x` `o` `u` | close this panel / close the others / bring back the last closed |
| `c` | the settings |
| `.` | sort every other list like this one, at the same place |
| `/` `b` | filter every list as you type / clear every list's filters |
| `w` | commit every list with changes |
| `s` | sync with the git remote |
| `t` | this list lends its tags to the global tags, or stops |

`gd` jumps to the editing list, and `e` `E` choose it.

</details>

## Settings

`space c` opens the settings panel:

- **tutor**: the version you're running. `enter` checks GitHub for a newer release, and `enter`
  again installs it, as `ttr upgrade` does. A `ttr` from Homebrew or the AUR says how they update
  it instead.
- **appearance**: the theme. `enter` drops down every theme, and each one goes on as you move to it.
  `enter` keeps it, `esc` puts the old one back.
- **sync**: the git remote your lists mirror to. `enter` sets it, `d` disconnects. Under it,
  *link windows*: on, every Tutor you have open in another terminal edits the same list, and `e`
  `E` in any of them choose it for all.
- **downloads**: the files Tutor keeps from Scryfall: every card and printing, the Tagger tags, every
  card's rulings, and its lists of keywords, types and card names. `enter` turns one off or on. Off,
  Tutor does without it: searches go to Scryfall, and rulings are fetched a card at a time.
- **cache**: what's downloaded, by kind, and how much room each takes, kept up to date as
  downloads land. `d` clears one, `r` fetches it again. Everything there can be downloaded again.

The rest is in files. `ttr init` writes every settings file with the defaults commented out; they
change nothing until you uncomment a line. Settings files may have `//` comments.

- `~/.config/ttr/keys.json`: rebind any key. `ttr keys --defaults` prints the whole keymap. A clash
  is reported on start, and that scope keeps its defaults until it's fixed.
- `~/.config/ttr/config.json`: which sorts `.` and `,` step through, in what order, and which way
  each one starts; `otag_prefix`, what `T o` and `T O` put in front of a Scryfall Tagger tag
  (`otag-` unless you change it, `""` for nothing); and `search_limit`, how many cards a search
  keeps, in the order it asked for (1000 unless you change it).
- Themes: `ttr theme` lists them, and `ttr theme <name>` switches. Dark: gruvbox, nord, tokyonight,
  dracula, catppuccin-mocha. Light: gruvbox-light, catppuccin-latte. `terminal`, the default, uses
  your terminal's own colors. Any other theme sets the terminal's background to its own while ttr
  runs and puts it back on quit. `ttr theme edit <name>` copies one into `~/.config/ttr/themes/` to
  change: a theme is fourteen palette colors, every role (borders, mana, rarity) follows from those,
  and you can point any role elsewhere. `"transparent": true` leaves the background to your
  terminal.

## Size and speed

Measured on my laptop (Intel i7-1355U, Linux):

- One 14 MB binary.
- It opens in about 30 ms, with the panels you left back on screen. Pinned tag lists add to that:
  with twelve of them, 21,000 cards in all, it's about 90 ms. Every card is loaded from disk behind
  that in about 60 ms.
- A search over all 35,000 cards takes 1 to 15 ms, and loading the first 1,000 of them about 20 ms.
- A key press is drawn in about 13 ms.
- It uses about 100 MB of memory on start and about 130 MB with the lists panel open and those
  twelve tag lists pinned. The weekly download peaks at 250 to 300 MB for the few seconds it takes
  to sort.
- What it downloads is kept on disk: about 150 MB, mostly every card and printing (67 MB), rulings
  and printing lists, plus about 100 KB for each card picture you've looked at. `ttr cache` shows
  what's there.

Only pictures, cards newer than the last download, Moxfield, and `alt+enter` searches still wait on
the network. Scryfall asks apps to send no more than ten requests and two searches a second, and
Tutor keeps to that.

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
A `ttr` from Homebrew or the AUR leaves the program itself to them (`brew uninstall ttr`,
`sudo pacman -R ttr`).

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

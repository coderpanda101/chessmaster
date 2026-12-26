# Chessmaster: a terminal chess game in Go

Chessmaster is a local two-player game for standard chess. Both players use the
same terminal and alternate turns. The terminal is an adapter: it reads text and
prints results, but the Go game service is the only component that advances a
game. There are no external Go dependencies.

- [Play a game](#play-a-game)
- [Build a release](#build-a-release)
- [What changed and why](#what-changed-and-why)
- [How the packages fit together](#how-the-packages-fit-together)
- [How a move becomes a new game state](#how-a-move-becomes-a-new-game-state)
- [Function-by-function guide](#function-by-function-guide)
- [Tests and reference positions](#tests-and-reference-positions)
- [Scope and future interfaces](#scope-and-future-interfaces)

## Play a game

From the repository root, using Go 1.25.4 or later:

```sh
go run ./cmd/chess
```

White starts. In the board display, uppercase letters are White's pieces,
lowercase letters are Black's, and `.` is an empty square. The board always
shows White's side at the bottom. An accepted move displays the updated board
and whose turn it is, whether that player is in check, or the final result. An
illegal move prints an error without advancing the turn.

| Input | What it does |
| --- | --- |
| `e2e4` | Moves a piece from `e2` to `e4`. Captures use the same two-square format. |
| `e1g1` | Castles White kingside if legal. Enter the king's move; the engine moves the rook. |
| `a7a8q` | Promotes to a queen. Use `r`, `b`, or `n` for a rook, bishop, or knight. A suffix is required on promotion moves, including captures. |
| `board` | Redisplays the board and status. |
| `moves e2` | Lists the current player's legal moves from `e2`. An empty square or an opposing piece has no moves to list. |
| `undo` | Takes back the last half-move, including its effect on checks, draws, and special moves. |
| `new` | Discards the current game and starts a standard new one. |
| `resign` | Ends the game in favor of the opponent of the player whose turn it is. |
| `claim` | Claims a draw if the current position qualifies by repetition or the 50-move rule. |
| `claim f6g8` | Claims based on what would happen after this legal move. On success the game ends without playing the announced move. |
| `help` / `quit` | Lists commands / exits. End-of-input also exits. |

Moves and commands are case-insensitive in the terminal. Enter only one
command or move per line. To play a short example through the actual executable:

```sh
printf '%s\n' f2f3 e7e5 g2g4 d8h4 quit | go run ./cmd/chess
```

This is Fool's Mate. After `d8h4`, Black's queen attacks White's king along
`h4-g3-f2-e1`. White cannot capture the queen, block the diagonal, or move the
king to safety. The output ends the game with `Status: Checkmate. Black wins.`

## Build a release

From the repository root, with Go 1.25.4 or later and `make`:

```sh
make build
./bin/chessmaster --version
./bin/chessmaster
```

The [Makefile](Makefile) reads `version` from [version.properties](version.properties)
and passes it to the Go linker as `main.version`. The binary does not need
the properties file at runtime. Builds made without the release flags
(including `go run ./cmd/chess --version`) report `Chessmaster dev`. To
prepare a new release, update the `version` property and add a matching
entry to [release-notes.txt](release-notes.txt) before building.

## What changed and why

| Area | Before | Implementation and rationale |
| --- | --- | --- |
| [Pieces](internal/domain/piece.go) and [board](internal/domain/board.go) | Piece colors and kinds were strings, a piece had a separate position field, and the starting board manually constructed pieces and overwrote the same error variable. | Kept the 64-element board and `a1` through `h8` ordering. Typed colors, kinds, and squares let the code distinguish those concepts. Only the board determines where a piece is. One loop loads both back ranks and both pawn ranks. |
| [Moves](internal/domain/move.go) and [position](internal/domain/game.go) | A piece method directly wrote to the board. It did not know whose turn it was or have enough state to handle all chess rules. | `Move` describes what the player wants, while `Position` contains the board and all data needed to validate it. Removed the incomplete piece-level mutation and result flags rather than leaving a second way to bypass the rules. |
| [Engine](internal/engine/) | Flat index offsets could allow a move to wrap from one edge to another. Paths, attack detection, and special moves were incomplete. | Validate using file and rank differences, trace paths where needed, and simulate each move before checking king safety. The same rules now drive submissions, move lists, castling, and game-result detection. |
| [Game service](internal/service/game.go) | There was no single owner of the turn, history, or result. | A service owns the live game and commits only fully validated changes. It also tracks repetition, records prior states, supports draw claims, and provides detached snapshots for clients. |
| [Terminal](internal/terminal/) and [entry point](cmd/chess/main.go) | The entry point was empty and there was no playable interface. | Added an ASCII board, input loop, commands, and clear rejection/result messages. Only the entry point binds the app to actual standard input and output. |
| [Tests](#tests-and-reference-positions) | No automated tests were present. | Added reference-position counts, targeted rule and service tests, and a scripted terminal game. The checks exercise the same move validation path as real play. |

## How the packages fit together

```text
cmd/chess
    |
    v
terminal -----> domain (parse input and display a snapshot)
    |
    v
service ------> domain (store a game, expose a snapshot)
    |
    v
engine -------> domain (read a position, calculate a new position)
```

- **Domain** defines data and notation, not legality. `ParseMove("e2e4")`
  can succeed whether it is White's turn or not. It has no knowledge of the
  current game.
- **Engine** owns the rules. It needs a `Position` and a proposed `Move`,
  not a service or a terminal. It returns a new value or a specific reason
  that the move was rejected. It can also calculate legal moves and results.
- **Service** owns one game's mutable state. It calls the engine, records
  moves and position occurrences, and supports actions that aren't board
  moves (such as resignation and a draw claim).
- **Terminal** accepts text, calls the service, and formats the result. It
  has no copy of the chess rules. The command package connects it to the
  operating system.

### The data model

| Type | Meaning and important invariants |
| --- | --- |
| `Color`, `PieceType`, `Piece` | `White` and `Black` are real colors. A zero-value piece has `NoColor` and `NoPiece` and represents an empty square. A real piece stores its color and kind, not its location. |
| `Board`, `Square` | `Board` is a value array, `[64]Piece`. Files are zero-based `a=0` through `h=7`; ranks are zero-based `1=0` through `8=7`. The index is `rank*8 + file`, so `a1=0`, `e2=12`, and `h8=63`. `NoSquare=-1` is not a valid board index. |
| `Move` | `From`, `To`, and `Promotion`. The promotion field is `NoPiece` for moves without a promotion. There are no castling or capture flags in the request: the engine infers those from the position. |
| `CastlingRights` | A bitmask with four independent flags. Moving a king loses both flags for that side. Moving a rook from its home corner or capturing the rook there loses that corner's flag. Moving a piece back does not regain rights. Undo can restore them because it restores the earlier position. |
| `Position` | The board, whose turn it is, the castling flags, the en passant target, and both move counters. A `Position` is comparable and copies by value, including its board. That makes it safe to simulate moves and to store positions as map keys. |
| `Outcome` | The status (`active`, `checkmate`, `stalemate`, `draw`, or `resigned`), whether the side to move is in check, the winning color if any, and the reason for a draw if the status is `draw`. |
| `GameState` | A public snapshot containing the position, outcome, and moves played in order. It does not expose the service's internal repetition counts or undo records. |

The **half-move clock** counts individual player moves since the last pawn
move or capture. Either event resets it to zero. The **full-move number**
starts at one and increments after each Black move. The en passant target is
the empty square a pawn passed over on a two-square push, not the square where
that pawn now stands. It is cleared on the next move unless that move supplies
a new target.

## How a move becomes a new game state

1. The terminal reads, for example, `e2e4`. `ParseMove` maps this to a `Move`
   with source `e2`, destination `e4`, and no promotion. Parsing only rejects
   malformed input; a well-formed move can still be illegal.
2. `GameService.MakeMove` requires an active game and passes the current
   position and proposed move to `engine.ApplyMove`. Nothing in the service
   has been changed yet.
3. `ApplyMove` checks the squares, the source piece and its ownership, and
   the destination. It validates the piece's movement, obstruction, and any
   promotion or special-move conditions.
4. It applies the move to a copy, including removing the passed pawn for
   en passant, moving the rook on castling, or changing the pawn's kind on
   promotion. It then checks the moving king on the *resulting* board.
   This catches pins and discovered attacks that were not present before the
   move, including attacks exposed by removing the en passant pawn.
5. A safe move updates castling rights, counters, and the next turn. For
   `e2e4` from the starting position, White's pawn is at `e4`, Black is to
   move, the en passant target is `e3`, and the half-move clock is zero.
6. The service computes the new position's occurrence count and asks
   `Evaluate` to determine check and the game status. It commits the new
   position and result only after both validation and evaluation succeed. It
   also saves the previous position and result with the move.
7. The terminal renders a snapshot. If parsing or validation failed, it
   prints the error instead and the same player can try again.

### Special moves and attacks

- **Pawn movement and attack are different.** Pawns push into empty squares
  in their own direction. The two-square push requires their starting rank
  and both squares to be empty. A diagonal step is an attack, and it is a
  legal pawn move only when capturing (including en passant). For king
  safety, a diagonal square can be attacked even when it is currently empty.
- **Attack detection is not legal-move generation.** The engine checks
  piece geometry and blockers without asking whether the attacking piece
  could legally move there while protecting its own king. A pinned piece
  therefore still attacks squares for king safety. The opposing king
  attacks adjacent squares; kings cannot move next to each other. The
  game ends at checkmate, not by capturing a king.
- **Castling is one move.** The correct king and rook must be on their home
  squares with the corresponding right intact. All squares between them
  must be empty, including the `b`-file on a queenside castle. The king's
  starting, transit, and destination squares must be safe. The rook may be
  under attack. The destination is checked after both pieces are moved.
- **En passant lasts one reply.** For example, after `e2e4 a7a6 e4e5 d7d5`,
  White may play `e5d6`: the white pawn goes to `d6` and the black pawn is
  removed from `d5`. Undo restores both pawns, White's turn, and the `d6`
  target so White can choose a different reply.
- **Promotion is part of the pawn move.** The pawn is replaced on the
  destination before checking the new board. All four legal choices are
  generated separately, so a player can choose an underpromotion.

### How results and undo work

After a legal move, the engine looks for at least one legal reply. If there
is none and the next player is in check, the result is **checkmate**. If there
is no reply but the player is not in check, the result is **stalemate**.
These are evaluated before the automatic draw thresholds.

| Draw condition | How it ends the game |
| --- | --- |
| Threefold repetition | Claim on the third or later occurrence, or announce a legal move that would create it. |
| Fivefold repetition | Automatic on the fifth occurrence. |
| 50-move rule | Claim at 100 half-moves without a pawn move or capture, or announce a qualifying move. |
| 75-move rule | Automatic at 150 such half-moves. Checkmate on the last move takes precedence. |
| Insufficient mating material | Automatic in the material cases recognized by the engine: only kings, a single bishop or knight besides the kings, or bishops only (apart from the kings) all on the same square color. |

A board diagram alone is not a repetition key. The same pieces must be on
the same squares, the same side must be to move, and the castling rights must
match. The en passant target matters only if the side to move can **legally**
capture there. A pinned pawn cannot make an otherwise identical position
different merely because an en passant target is recorded. The move
counters are excluded from the key. The initial position is counted once,
and occurrences do not have to be consecutive.

For example, play the cycle `g1f3 g8f6 f3g1 f6g8` twice. The initial
position has now occurred three times and White can type `claim`; the
position is not automatically drawn. After the first cycle and the first
three moves of the second cycle, Black can instead type `claim f6g8`.
That validates the move and evaluates the would-be position without
committing it. An unsuccessful claim leaves the game unchanged.

Undo removes one played move and its recorded position occurrence. It
restores the prior board, turn, flags, counters, check status, and result
together. When used after checkmate or an automatic draw it reopens the
game. After a resignation or a claim it still undoes the last **played move**;
it is not an independent command to cancel the result. If no move was
played, there is nothing to undo and `new` starts another game.

For the rules behind attacks, castling, promotion, and draw thresholds, see
articles 3, 5, and 9 of the [FIDE Laws of Chess](https://handbook.fide.com/chapter/E012023).
See [Scope and future interfaces](#scope-and-future-interfaces) for the
limits of the local game compared with tournament adjudication.

## Function-by-function guide

### Domain: representing positions and notation

| Function | What it does and who uses it |
| --- | --- |
| [`Color.Opponent`](internal/domain/piece.go) | Flips White and Black; returns `NoColor` for an unspecified color. The engine uses it to inspect hostile attacks and advance turns; the service uses it to award a resignation win. |
| [`Color.String`](internal/domain/piece.go) | Gives a color a human-readable name for the terminal or errors. It does not affect the typed value used by the rules. |
| [`NewBoard`](internal/domain/board.go) | Places both back ranks in rook-knight-bishop-queen-king-bishop-knight-rook order and the pawns on ranks 2 and 7. The rest of the array stays empty. |
| [`SquareAt`](internal/domain/board.go) | Combines bounded file and rank indexes into a square, or returns `NoSquare` if either coordinate is off-board. It prevents edge wraparound when computing a neighbor. |
| [`ParseSquare`](internal/domain/board.go) | Reads a lowercase coordinate from `a1` to `h8`. Invalid length, file, or rank returns an error with the original text; the terminal and `ParseMove` normalize case before calling it. |
| [`Square.IsValid`](internal/domain/board.go) | Tests whether the value can index the board. Call it before using a square supplied to the typed engine or service. |
| [`Square.File` and `Square.Rank`](internal/domain/board.go) | Extract the column with remainder and the row with integer division. These operations assume a valid square and are the basis of movement geometry. |
| [`Square.String`](internal/domain/board.go) | Converts a valid square back to two characters. It shows `-` for an absent or out-of-range square instead of formatting it as a board coordinate. |
| [`ParseMove`](internal/domain/move.go) | Trims whitespace, folds case, reads two squares, and decodes an optional `q`, `r`, `b`, or `n`. It only interprets notation. It does not inspect the board or decide whether a suffix is required. |
| [`Move.String`](internal/domain/move.go) | Produces the coordinate notation for a move, with a suffix when it carries one of the four promotion kinds. Used by the terminal for move acknowledgments and legal-move lists. |
| [`NewPosition`](internal/domain/game.go) | Creates the starting board with White to move, all rights available, no en passant square, and move counters at zero half-moves and full-move one. Used whenever the service starts a game. |

### Engine: application, movement, and threats

| Function | What it does and why |
| --- | --- |
| [`ApplyMove`](internal/engine/move.go) | The authoritative validator and pure position transition. It checks coordinates, turn, ownership, and king capture; validates movement and promotion; simulates the full move; rejects self-check; and prepares counters, rights, and the next turn. Returning the original position on error makes failures non-destructive. |
| [`isPromotionRank`](internal/engine/move.go) | Recognizes rank 8 for White or rank 1 for Black. Both `ApplyMove` and the move iterator use it so legal-move listings agree with submitted moves. |
| [`validatePawnMove`](internal/engine/move.go) | Checks a one-step push, a home-rank double push with clear path, a diagonal capture, or an en passant capture backed by a real opposing pawn on the adjacent square. The outer validator checks ownership; this helper handles pawn-specific geometry. |
| [`validateCastle`](internal/engine/move.go) | Checks the home king square, side's right, presence of the correct rook, the path, and safety at the starting and transit squares. The transit safety test moves the king off its original square on a temporary board. The general self-check test validates the final square. |
| [`castleRookSquares`](internal/engine/move.go) | Maps a king castle move to its rook origin and destination: `a` to `d` or `h` to `f` on the king's rank. The destination is also the king's transit square. |
| [`castleRights`](internal/engine/move.go) | Returns a color's home rank and its two castling bit flags. Centralizes the White/Black difference for both validation and rights updates. |
| [`revokeRookRight`](internal/engine/move.go) | Clears the supplied color's matching flag only when the rook's square was a home corner. Used for a rook that moves or that is captured. |
| [`kingInCheck`](internal/engine/attack.go) | Finds one side's king and asks whether the other side attacks its square. A position without that king returns an explicit error instead of behaving as if the king were safe. |
| [`isAttacked`](internal/engine/attack.go) | Scans the attacking side's pieces against the target. Uses pawn attack geometry and otherwise checks the movement shape and blockers, without recursively asking for legal moves or adding castling to king attacks. |
| [`pawnAttacks`](internal/engine/attack.go) | Tests for a diagonal one-step offset in the pawn's direction. Used both in pawn move validation and to detect attacks, regardless of occupancy. |
| [`pawnDirection`](internal/engine/attack.go) | Gives White a rank delta of `+1` and Black `-1`. This keeps pawn pushes, captures, and en passant origin checks consistent. |
| [`validatePieceMove`](internal/engine/attack.go) | For knights, checks a two-by-one offset; for kings, checks adjacency. For rooks, bishops, and queens, checks their respective straight or diagonal shapes and then calls `clearPath`. Calls operate on valid coordinates. |
| [`clearPath`](internal/engine/attack.go) | Walks from one square toward another along an already validated line, rejecting any occupied intermediate square. It excludes both endpoints; a legal slider can capture a piece on the destination. |
| [`abs` and `sign`](internal/engine/attack.go) | Provide unsigned distance and the direction of one step (`-1`, `0`, or `+1`). Separating distance from direction simplifies coordinate-based validation. |

### Engine: enumeration, result detection, and repetition

| Function | What it does and why |
| --- | --- |
| [`LegalMoves`](internal/engine/status.go) | Collects the legal moves for one source square into a slice for the service. The iterator orders destinations by board index and tries queen, rook, bishop, then knight for promotions. |
| [`movesFrom`](internal/engine/status.go) | Yields moves lazily for the current player's piece. It tries board destinations (and four variants on a promotion rank) using `ApplyMove`. A caller can stop after the first legal result. This deliberately favors one validation path over a second optimized but potentially inconsistent generator. |
| [`hasLegalMove`](internal/engine/status.go) | Walks source squares until the iterator yields one legal move. It needs only a yes/no answer for adjudication, not a full move list. |
| [`Evaluate`](internal/engine/status.go) | Checks the side to move, then distinguishes mate from stalemate, then checks insufficient material, fivefold repetition, and 150 half-moves. If none applies the game is active, with a separate check flag. The service supplies the repetition count; the engine does not own game history. |
| [`ClaimableDraw`](internal/engine/status.go) | Checks the separate claim thresholds of three occurrences or 100 half-moves and returns the reason, or an empty reason if neither applies. It can evaluate an actual or simulated position. |
| [`RepetitionKey`](internal/engine/status.go) | Copies the position, clears the counters, and keeps the en passant target only if an adjacent friendly pawn can legally capture there. Called when recording, claiming, or undoing a position. The real position is not changed. |
| [`insufficientMaterial`](internal/engine/status.go) | Looks for the recognized no-mate material patterns. A pawn, rook, queen, bishops on both square colors, or two knights can prevent this shortcut from declaring a draw; inability to *force* mate is not the same as impossibility of mate. |

### Service: game lifecycle and state

Internally, `GameService` keeps the current position and outcome, a slice of
`playedMove` records, and a map of normalized positions to occurrence counts.
Each `playedMove` holds the move plus the **previous** position and outcome.
Storing full values avoids a different reverse-move algorithm for each kind
of capture, castle, or promotion.

| Function | What it does and why |
| --- | --- |
| [`NewGameService`](internal/service/game.go) | Allocates a service and starts its first game. Construct a service this way or call `StartGame` before using it. |
| [`GameService.StartGame`](internal/service/game.go) | Resets the position and outcome, empties history, and sets the starting position's occurrence count to one. Used by the constructor and `new`. |
| [`GameService.MakeMove`](internal/service/game.go) | Rejects requests after a game ends. Validates with `ApplyMove`, computes the prospective count and outcome, and then commits position, result, history, and count together. Neither an illegal move nor an evaluation error can create a partial history entry. |
| [`GameService.GetState`](internal/service/game.go) | Returns the position and outcome by value and builds a fresh history slice. A caller can inspect or alter its snapshot without modifying the game. |
| [`GameService.GetLegalMoves`](internal/service/game.go) | Rejects an ended game or invalid square and asks the engine for legal choices on that square. A valid square can have no moves without it being an input error. |
| [`GameService.UndoMove`](internal/service/game.go) | Rejects empty history. Otherwise decrements or removes the outgoing position's count, restores the saved state, and truncates the final move. Positions that remain in history keep their counts. |
| [`GameService.Resign`](internal/service/game.go) | Ends an active game, giving the win to the opponent of the side to move. Does not change the board, counts, or history. |
| [`GameService.ClaimDraw`](internal/service/game.go) | Checks an active game's current position, or simulates a supplied legal move and adds one virtual occurrence. On a valid claim it changes only the outcome; on error it leaves everything untouched. |

### Terminal: commands and presentation

| Function | What it does and why |
| --- | --- |
| [`main`](cmd/chess/main.go) | Prints the build version and exits when called with `--version`; otherwise passes standard input and output to `terminal.Run`. Reports I/O failures to standard error and exits with a nonzero status. |
| [`Run`](internal/terminal/terminal.go) | Starts a service, prints the initial board and prompt, and scans input one line at a time. Command errors are displayed and play continues; read/write failures are returned. Taking an `io.Reader` and `io.Writer` allows the same loop to run interactively and in tests. |
| [`executeCommand`](internal/terminal/terminal.go) | Normalizes input, checks argument counts, routes named commands, and parses other single tokens as moves. It returns response text, a quit flag, or an error. All state-changing commands call the service. |
| [`renderBoard`](internal/terminal/display.go) | Walks ranks 8 down to 1 and files `a` through `h` on a snapshot. Renders cells, coordinates, and either the active side and check status or the final result. It never mutates the position. |
| [`pieceSymbol`](internal/terminal/display.go) | Maps kinds to `K Q R B N P`, uses lowercase for Black, and uses a dot for empty squares. The domain and engine do not depend on these display choices. |

## Tests and reference positions

```sh
go test ./...
go vet ./...
go build ./...
```

| Test | What it verifies |
| --- | --- |
| [`TestPerftReferencePositions`](internal/engine/engine_test.go) | Counts legal move sequences at several depths rather than only checking a few first moves. This catches geometry, capture, check, and castling mistakes that can appear several moves after the starting position. |
| [`TestRejectingMovePreservesPosition`](internal/engine/engine_test.go) | Covers an opponent's piece, an empty source, a friendly destination, a blocked path, an edge wrap, illegal pawn behavior, and king safety. A rejected move must return the exact original position. |
| [`TestCastlingPathAndAttacks`](internal/engine/engine_test.go) | Exercises a legal queenside castle, an obstructed queenside path, attacks on the three king squares, lost rights after a corner rook capture, and rights that stay lost when a rook returns home. |
| [`TestEnPassantAndRepetitionKey`](internal/engine/engine_test.go) | Checks the captured pawn's actual square, opportunity expiry, illegal capture under a pin, and whether the en passant target should distinguish two repetition keys. |
| [`TestPromotion`](internal/engine/engine_test.go) | Requires a suffix, lists all four White choices, and verifies a Black capture that underpromotes to a knight on rank 1. |
| [`TestEvaluateEndings`](internal/engine/engine_test.go) | Distinguishes checkmate, stalemate, insufficient material, an active game below the automatic thresholds, and the 75-move draw. It also verifies checkmate precedence over automatic draws. |
| [`TestUndoRestoresWholePosition`](internal/service/game_test.go) | Compares complete snapshots before and after undoing a double pawn push and an en passant capture. |
| [`TestGameLifecycleAndSnapshotIsolation`](internal/service/game_test.go) | Checks undo with empty history, independent snapshots, resignation, rejecting moves after the game ends, and a clean reset. |
| [`TestClaimDrawByRepetition`](internal/service/game_test.go) | Rejects an early claim, tests claims based on the current and announced positions, and verifies that an announced move is not played. |
| [`TestFivefoldRepetitionWithUndo`](internal/service/game_test.go) | Verifies the actual fifth occurrence ends the game, replaying an undone move doesn't inflate the count, and undo can reopen the game. |
| [`TestFiftyMoveClaimThreshold`](internal/service/game_test.go) | Distinguishes 99 half-moves from 100 using a legal non-capturing knight move. |
| [`TestPlayThroughCheckmate`](internal/terminal/terminal_test.go) | Drives the real terminal loop with input lines for legal moves, invalid coordinates, a wrong turn, Fool's Mate, a rejected post-game move, undo, resignation, new game, and quit. |
| [`TestRunReturnsInputFailure`](internal/terminal/terminal_test.go) | Simulates a reader failure and checks that it is surfaced rather than treated as ordinary end-of-input. |

The engine test helpers are `testPosition` (loads the piece-placement part
of a FEN diagram for fixtures), `testMove` (parses a move or fails the test),
`play` (applies one move or fails the test), and `perft` (recursively counts
the leaf nodes of the legal move tree at a specified depth). The service
test helpers `moveFrom` and `playMoves` parse notation and submit a sequence
of moves, failing as soon as a fixture move is invalid.

In **perft**, depth one is the number of legal moves now. Depth two sums the
number of legal replies to each of those moves. Deeper levels continue the
same way. The count is for **sequences**, not distinct boards. It exercises
legal board moves without applying game-history-based draw rules.

| Reference position | Depth 1 | Depth 2 | Depth 3 | Depth 4 |
| --- | ---: | ---: | ---: | ---: |
| Starting position | 20 | 400 | 8,902 | 197,281 |
| Kiwipete | 48 | 2,039 | 97,862 | Not tested |

Published counts: [Chess Programming Wiki, Perft Results](https://www.chessprogramming.org/Perft_Results).

## Scope and future interfaces

This version is a single, in-memory local game, not a tournament arbiter.
There is no clock, network play, draw-by-agreement command, production FEN
or PGN support, AI opponent, REST server, or persistence. Dead-position
detection recognizes the documented material cases, not every impossible
mate that might arise from a locked board. Resignation is a concession in
this interface; it does not run a separate search for whether the other
side could ever mate. Invalid draw claims are ordinary non-mutating command
errors, not tournament penalties.

A future UI can start a `GameService`, submit typed moves, fetch a snapshot
and a square's legal moves, and request undo, resignation, or a draw claim.
An HTTP adapter would add request/response conversion, game IDs, and
serialization of concurrent operations on each game. The service is
currently used by a single terminal loop, not thread-safe by itself. The
adapter should leave move legality and results in the existing engine.

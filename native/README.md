# Handwritten Ma'at compiler for Linux x86-64

`maat.hex` contains the literal bytes of a static executable. The instruction
descriptions and addresses after `#` are comments. From the repository root:

```sh
mkdir -p dist && sed 's/#.*//' native/maat.hex | xxd -r -p > dist/maatc && chmod +x dist/maatc
dist/maatc < examples/𓉐/primes/𓈗.maat > dist/primes && chmod +x dist/primes
echo 10 | dist/primes
```

The compiler takes the whole poem on stdin. It checks each line, interns
names, builds records for the recitation and rules, then validates references
and denials before writing anything. A rejected poem reports `line:column`
on stderr and exits with status 1. There is no file name check. The resulting
file runs on its own; stdin now supplies numbers for hearing.

## Emitting the same format

All offsets below are hexadecimal. Copy bytes `[0, 928)` from the compiler.
They contain the ELF64 header, two program headers and the complete runtime.
Append the records below, starting with the root. Patch these little-endian
fields in the copy, where `N` is the byte length of the appended data:

| File offset | Width in bytes | Value |
| --- | --- | --- |
| `18` | 8 | `400704` (runtime entry) |
| `60`, `68` | 8 each | `928` (RX file and memory sizes) |
| `78` | 4 | `1` (enable the RW `PT_LOAD`) |
| `98`, `a0` | 8 each | `N` (RW file and memory sizes) |

The headers map code at `400000` and data at `60000928`. Every data
reference is `60000000` plus the target's **file offset**. A null pointer
is zero. Each field is an eight-byte little-endian word unless marked as
bytes. Align each record to eight bytes, zeroing unused fields and padding.
Only the root has a fixed position. No source text or name spellings are
needed beyond literal signs to write.

| Record | Fields in order |
| --- | --- |
| Root | First recitation rule, first feather rule, first phrase, first name, `1`, `0`, pointer to root + `20` |
| Name | Next name, spoken flag (cleared at the start of each breath) |
| Chord or denial list | One pointer per name, then zero |
| Number | Reference count `1`, digit count, one byte per decimal digit (0–9, least significant first); zero has no digits |
| Constant | Pointer to a number |
| Phrase node | Next phrase (final node only), previous node of this phrase, name, current number pointer (initially null) |
| Literal | Byte count, raw UTF-8 bytes |
| Rule | Next rule, heart, call, denials, spoken chord, literal, written phrase |

The last three words of the root provide a permanent zero and a constant
pointing to it. Keep both rule lists in source order. A recitation rule has
a null call, its preceding gap as heart (default: root + `30`), and a spoken
chord. The first recitation starts at time zero. A feather has a nonempty
call. Its heart is null for hearing, a constant pointer, or the address of
the final phrase node's current number field (`node + 18`). A written phrase
uses the same field address. At most one of the three answer fields is set;
all three null means write the heart's silence.

## Execution and limits

The runtime jumps between due times. Stable insertion in a sorted list
keeps ties in weighing order. It delivers all answers due now, finishes the
line, cancels pending denials, updates phrase nodes backwards, then tests
feathers in order. A proper prefix remembers its first breath plus its
number of gaps. Subtracting that value and one from the final breath gives
the silence. Queued answers retain the numbers measured when they began.

Times and silences grow with available memory. Runtime blocks are reused
by size. The compiler keeps the source and tokens in memory and maps the
output at its target addresses. Failed `brk` or `mmap` requests report
`out of memory` and exit with status 1. As with any Linux process, the
kernel can also terminate it under memory pressure.

Use blocking standard input and output. On a temporarily empty nonblocking
input pipe or a full nonblocking output pipe, the native program reports
`I/O error` while Go waits. A closed standard descriptor also gives
`I/O error` in the native program; Go exits with status 0.

Name lookup and event insertion use linear scans, so repeated operations
can take quadratic time. In review measurements, compiling 20,000 distinct
names took about 0.65 s (Go: 8 ms), and running 20,000 staggered pending
answers took about 1.25 s (Go: 20 ms).

`go test ./native` compares the example executables with Go on Linux amd64.

/*
Package consolizer is a console user interface toolkit for building terminal applications with layered text,
images, and interactive widgets.

Wide-character support:

CJK (double-width) runes - Chinese, Japanese, and Korean ideographs, kana, hangul, and the fullwidth forms
block - are fully supported. Every character write goes through one wide-aware cell writer that emits a trailing
placeholder cell for a wide rune, and every width decision (layout, centring, truncation, viewport scrolling,
word wrap, hit testing) is made in printed columns rather than rune counts. It is safe to put CJK text into any
built-in widget without alignment, truncation, cursor, scroll, or hit-test defects.

Grapheme clusters are not supported. Emoji, emoji ZWJ sequences, and standalone combining marks are treated as
independent runes by the width oracle and may not render or measure as a single glyph.

Concurrency:

Every exported function and method that reads or changes layers, controls, or focus is safe to call from any
goroutine while the terminal is running. Input is handled on a background goroutine started by InitializeTerminal,
and the package serializes that goroutine, its periodic timer, every redraw, and every call from the application
behind one internal lock, so no goroutine ever sees a layer or control half way through a change by another.

A hook the package calls, such as a text field's OnValueChanged, runs on the input goroutine with that lock
released, so it may call any exported function, but it runs concurrently with the application's own goroutines.

The package keeps the state of its layers and controls to itself. Every control is read and changed through the
methods of the instance returned when it was added, such as a SelectorInstanceType, so the lock always applies.
*/
package consolizer

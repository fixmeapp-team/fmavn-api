---
name: naming-conventions
description: Naming and member-ordering rules for all code in this repository. Use whenever writing, editing, reviewing or refactoring code — naming functions, methods, variables, parameters, fields, constants, types, modules or files, or ordering members inside a class, impl block or trait.
---

# Naming conventions

Follow these rules for every name you create or change. When you edit existing code, new names follow the rules even if the surrounding code does not.

## Rule 1: functions and methods start with a verb

A function does something, so its name says what it does.

| Don't | Do |
|---|---|
| `fn token_text(&self)` | `fn get_token_text(&self)` |
| `fn precedence(op)` | `fn find_operator_precedence(op)` |
| `fn is_keyword(word)` is fine | `is_`, `has_`, `can_`, `should_` count as verbs for booleans |
| `public function excerpt()` | `public function makeExcerpt()` |
| `def report(items)` | `def write_report(item_list)` |

Common verbs: get, set, find, read, write, parse, lex, build, make, create, convert, check, compare, collect, emit, push, skip, expect, handle, render, run, load, store.

## Rule 2: every name has at least two words

Variables, parameters, fields, constants, functions, methods, types, traits, enums, modules and files all use two words or more. One word is almost never specific enough: words like "token", "node", "value" and "type" each mean several things.

| Don't | Do |
|---|---|
| `let pos = ...` | `let byte_offset = ...` |
| `let i = 0` | `let char_index = 0` |
| `for t in tokens` | `for token_item in token_items` |
| `struct Parser` (new types) | `struct StatementParser` |
| `const MAX: usize` | `const MAX_NESTING_DEPTH: usize` |
| `$user` | `$currentUser` |
| `\|x\|` (closure parameter) | `\|source_line\|` |

Two words joined by the language's convention count as two words:

- snake_case in Rust, Python and shell;
- camelCase for PHP and JavaScript/TypeScript variables and methods;
- PascalCase for types and classes;
- SCREAMING_SNAKE_CASE for constants.

## Rule 3: no irregular plural nouns

A name may use a **regular plural**: exactly the singular noun plus `s`, so the singular is found by dropping the `s` (`tokens`, `shards`, `errors`, `posts`, `list_shards`).

Any other plural is irregular, and a name never uses it:

- plurals in `-ies` (categories);
- plurals in `-es` (boxes, matches, statuses);
- plurals in `-ves` (leaves);
- changed words (children, people, indices, criteria);
- nouns with no plural of their own (news, data, series, information).

Use the singular noun followed by a collection suffix instead:

- `_items` (preferred) for any collection: Vec, slice, array, list, set, iterator;
- `_elements` when the items are elements of a structure (array elements, AST child elements);
- `_map` for a map keyed by something (HashMap, PHP associative array used as a lookup), for example `keyword_kind_map`.

The suffix is always fine for regular plurals too: `token_items` and `tokens` are both correct.

| Don't | Do |
|---|---|
| `product_categories` | `product_category_items` |
| `news` | `news_items` |
| `children` | `child_node_items` |
| `indices` | `byte_index_items` |
| `matches` | `regex_match_items` |
| `$categories` | `$categoryItems` |
| count of things | `token_count` (a count is one number, so no suffix) |

Regular plurals that are fine: `tokens`, `shards`, `error_lines`, `$posts`, `fn collect_arguments()`, `fn list_shards()`, `class SettingStore` or `class Settings`.

Type names are singular (`TokenKind`, not `TokenKinds`). A type that holds many things takes a collection suffix: `TokenItemList`, `ErrorItemSet`.

## Rule 4: members in order of visibility

Inside a class, impl block or trait, declare members from most to least visible, and constants before methods in each group:

1. public constants, then public methods;
2. protected constants, then protected methods;
3. private constants, then private methods.

Properties follow the same order: public, protected, private. In PHP, properties go before methods in each group, after constants.

PHP:

```php
class PostSummaryRenderer
{
    public const string DEFAULT_SEPARATOR = ' · ';

    public function renderSummary(Post $blogPost): string { ... }

    protected const int EXCERPT_WORD_LIMIT = 30;

    protected function makeExcerpt(string $bodyText): string { ... }

    private function stripBlockMarkup(string $bodyText): string { ... }
}
```

Rust has no `protected`; its levels map like this:

| PHP | Rust |
|---|---|
| public | `pub` |
| protected | `pub(crate)`, `pub(super)`, `pub(in ...)` |
| private | no modifier |

```rust
impl StatementParser<'src> {
    pub const MAX_NESTING_DEPTH: usize = 10_000;

    pub fn parse_statement_items(&mut self) -> Vec<Stmt> { ... }

    pub(crate) fn expect_semicolon_token(&mut self) -> bool { ... }

    const LOOKAHEAD_LIMIT: usize = 2;

    fn skip_trivia_items(&mut self) { ... }
}
```

Struct fields follow the same order: `pub`, then `pub(crate)`, then private.

## Exceptions

Only names that something outside our control fixes:

- methods required by a trait or interface you implement (`fmt`, `next`, `from`, `eq`, `default`, `drop`; PHP's `__construct`, `__toString`, `handle`, `up`, `down`, `boot`);
- Rust's `new` constructor convention;
- names a framework looks up by convention, such as an Eloquent relation (`posts()`), a Laravel attribute accessor, a PHPUnit `setUp`, a Blade component property or a route parameter;
- names that copy PHP itself: token kinds that mirror `T_*` names, PHP function names in an extension (`strlen`), and PHP keywords;
- file and directory names fixed by tools (`Cargo.toml`, `mod.rs`, `lib.rs`, `main.rs`, `tests.rs`, `artisan`);
- field, parameter and enum value names fixed by the API contract (`fmavn-contracts`) or by clients generated from it, such as `status` or `total` on a booking model.

When one of these forces a name, leave it as it is; everything you name around it still follows the rules. For example, a generated `Booking` model keeps `status`, but a domain class you write from it uses `bookingStatus`.

These rules cover names in code. Names on the wire (JSON fields, paths, query parameters) follow `fmavn-contracts/docs/conventions/api-naming.md`.

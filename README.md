# Microsoft

> **NOTE**: This project is neither maintained nor endorsed by Microsoft.

This repository contains a [Vale-compatible](https://github.com/vale-cli/vale) implementation of the [*Microsoft Writing Style Guide*](https://docs.microsoft.com/en-us/style-guide/welcome/) ([LICENSE](https://github.com/MicrosoftDocs/microsoft-style-guide/blob/master/LICENSE)).

## Getting started

To get started, add the package to your configuration file (as shown below) and then run `vale sync`.

```ini
StylesPath = styles
MinAlertLevel = suggestion

Packages = Microsoft

[*]
BasedOnStyles = Vale, Microsoft
```

The style needs Vale 3.4.1 or later. From Vale 3.23.0, `vale sync` installs the
newest release your Vale supports.

See [Packages](https://docs.vale.sh/keys/packages) for more information.

## Customizing

Browse every rule in the [style explorer](https://vale.sh/explorer/microsoft). To fit the style to your project:

- **Switch a rule off, or change its level**, in [your `.vale.ini`](https://docs.vale.sh/topics/styles#switching-rules-on):

  ```ini
  [*.md]
  BasedOnStyles = Vale, Microsoft

  Microsoft.Passive = NO
  Microsoft.Headings = suggestion
  ```

- **Accept your own names and terms** with a [vocabulary](https://docs.vale.sh/keys/vocabularies). Every rule treats its entries as exceptions.

- **Change what a rule matches** by [extending it](https://docs.vale.sh/topics/styles#extending-another-rule) in a style of your own, then switching the original off. This needs Vale 3.20.0 or later:

  ```yaml
  # styles/House/Terms.yml
  extends: Microsoft.Terms
  swap-:
    - reboot
  ```

- **Decide when to take an update** by [pinning a release](https://docs.vale.sh/guides/stable-builds#pin-your-packages). A new release can add warnings and suggestions.

For general-purpose rules to build a style from, see [Std](https://vale.sh/explorer/std).

## Repository structure

<dl>
  <dt><a href="https://github.com/vale-cli/Microsoft/tree/master/Microsoft"><code>/Microsoft</code></a></dt>
  <dd>The <a href="http://yaml.org/">YAML</a>-based rule implementations that make up our style.</dd>

  <dt><a href="https://github.com/vale-cli/Microsoft/tree/master/fixtures"><code>/fixtures</code></a></dt>
  <dd>The individual unit tests. Each directory should be named after a rule found in <code>/Microsoft</code> and include its own <code>.vale.ini</code> file that isolates its target rule.</dd>

  <dt><a href="https://github.com/vale-cli/Microsoft/tree/master/testdata"><code>/testdata</code></a></dt>
  <dd>The expected Vale output for each fixture directory, one <code>&lt;Rule&gt;.ct</code> file per fixture. We use <a href="https://github.com/google/go-cmdtest">go-cmdtest</a> to run Vale against each fixture and compare its output. Run the suite with <code>go test ./...</code>; regenerate the expectations after an intentional change with <code>go test ./... -update</code>.</dd>

  <dt><a href="https://github.com/vale-cli/Microsoft/tree/master/coverage"><code>/coverage</code></a></dt>
  <dd>How much of the style guide we implement, tracked topic by topic. Each file mirrors one top-level section of the guide, and each key is a subtopic set to <code>true</code> or <code>false</code>, optionally followed by a comment naming the rules that implement it.</dd>
</dl>

## Coverage

Run `go test -v -run TestCoverage ./...` to print the current figures:

```
  guidelines:     37/64 (57.8%)
  A-Z word list:  106/849 (12.5%)
```

The two are reported separately because the A–Z word list is roughly ten times
the size of everything else, so a single combined percentage tells you almost
nothing about the guidelines.

The same test enforces what keeps the number honest: values must be exactly
`true` or `false`, and every rule named in a comment must still exist. A rule
that's renamed or merged away therefore can't leave a topic silently claiming
coverage it no longer has.

Sections of the guide that describe process rather than prose have no manifest,
since there's nothing there for a linter to check: Checklists, Content planning,
Design planning, Final publishing review, Search and writing, and Top 10 tips.
Scannable content and Text formatting are also absent for now; their
lintable subtopics (headings, sentence-style capitalization) are already counted
under `capitalization.yml`, and listing them again would double-count.

## Extension points

| Check | Implementations |
|:---:|:---|
| [`existence`](https://docs.vale.sh/checks/existence) | [`AMPM.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/AMPM.yml), [`Accessibility.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Accessibility.yml), [`Adverbs.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Adverbs.yml), [`Auto.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Auto.yml), [`Avoid.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Avoid.yml), [`Dashes.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Dashes.yml), [`DateFormat.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/DateFormat.yml), [`DateNumbers.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/DateNumbers.yml), [`DateOrder.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/DateOrder.yml), [`Ellipses.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Ellipses.yml), [`ExclamationPoints.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/ExclamationPoints.yml), [`FirstPerson.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/FirstPerson.yml), [`Gender.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Gender.yml), [`GeneralURL.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/GeneralURL.yml), [`HeadingAcronyms.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/HeadingAcronyms.yml), [`HeadingColons.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/HeadingColons.yml), [`HeadingPunctuation.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/HeadingPunctuation.yml), [`Hyphens.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Hyphens.yml), [`Negative.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Negative.yml), [`Ordinal.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Ordinal.yml), [`OxfordComma.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/OxfordComma.yml), [`Passive.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Passive.yml), [`Percentages.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Percentages.yml), [`Plurals.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Plurals.yml), [`QuestionMarks.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/QuestionMarks.yml), [`Quotes.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Quotes.yml), [`RangeTime.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/RangeTime.yml), [`Semicolon.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Semicolon.yml), [`Spacing.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Spacing.yml), [`Suspended.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Suspended.yml), [`UIVerbs.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/UIVerbs.yml), [`Units.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Units.yml), [`Uppercase.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Uppercase.yml), [`Vocab.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Vocab.yml), [`We.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/We.yml) |
| [`substitution`](https://docs.vale.sh/checks/substitution) | [`BiasFree.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/BiasFree.yml), [`Contractions.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Contractions.yml), [`Foreign.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Foreign.yml), [`GenderBias.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/GenderBias.yml), [`Jargon.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Jargon.yml), [`Militaristic.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Militaristic.yml), [`Terms.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Terms.yml), [`URLFormat.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/URLFormat.yml), [`Wordiness.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Wordiness.yml) |
| [`occurrence`](https://docs.vale.sh/checks/occurrence) | [`SentenceLength.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/SentenceLength.yml) |
| [`repetition`](https://docs.vale.sh/checks/repetition) | N/A |
| [`consistency`](https://docs.vale.sh/checks/consistency) | N/A |
| [`capitalization`](https://docs.vale.sh/checks/capitalization) | [`Headings.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Headings.yml) |
| [`conditional`](https://docs.vale.sh/checks/conditional) | [`Acronyms.yml`](https://github.com/vale-cli/Microsoft/blob/master/Microsoft/Acronyms.yml) |
| [`metric`](https://docs.vale.sh/checks/metric) | N/A |
| [`spelling`](https://docs.vale.sh/checks/spelling) | N/A |
| [`sequence`](https://docs.vale.sh/checks/sequence) | N/A |
| [`script`](https://docs.vale.sh/checks/script) | N/A |
| [`readability`](https://docs.vale.sh/checks/readability) | N/A |



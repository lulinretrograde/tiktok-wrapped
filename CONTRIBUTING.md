# Contributing

Thanks for wanting to help!

1. Fork and clone the repo; you need Go (see `go.mod` for the version).
2. `make run` opens the slideshow on the synthetic sample export.
3. `make lint test` must pass before you open a pull request.
4. If you change how a slide looks, run `make screenshots`
   (needs [freeze](https://github.com/charmbracelet/freeze)) and commit the new images.

## Privacy

Never commit a real TikTok export, and never paste real usernames or messages into
issues, tests or screenshots. Use `testdata/sample_export.json`, or extend
`scripts/gen_sample.py` if you need data for a new stat.

## Code layout

| file          | what's in it                                    |
|---------------|-------------------------------------------------|
| `data.go`     | export structs, parsing and all stat maths      |
| `main.go`     | slides, styling, the Bubble Tea model, CLI flags |
| `wrapped_test.go` | tests against the sample export             |

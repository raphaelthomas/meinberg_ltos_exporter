# Contributing

Contributions are welcome, preferably small and focused.

## Before Opening a Pull Request

- Open an issue first for anything beyond a typo or an obvious bug.
- Report vulnerabilities as described in [SECURITY.md](SECURITY.md),
  not in a public issue.
- Changes should fix a problem seen on a real device or in a real
  deployment. Say which device, LTOS version and setup.
- New or changed metrics need an API response from a real device.
  Use the device report issue template to share one.

## Pull Requests

- One change per pull request.
- The pipeline must pass.

Pull requests that don't fix an observed problem, such as speculative
hardening or refactoring, may be closed without review.

## Local Development

### Adding New Test Data Files

1. Save the API JSON response in `tests/testdata/` using a descriptive name
   (e.g. `m600-gps.json`).
1. Generate and validate the expected metrics output using the following:

   ```sh
   UPDATE_GOLDEN=1 make test
   ```

1. Open a pull request with the new test data file and the updated golden file.
   CI will validate the new test data and metrics output.

### Running with Mock API

Run the following in three separate terminal windows:

1. A mock LTOS API serving static test data. Supply a file from
   `tests/testdata/` as static API JSON response via `FILE`:

   ```sh
   make mock-api FILE=tests/testdata/m600-gps.json AUTH_USER=myuser AUTH_PASS=mypass
   ```

1. Run the exporter (triggers a build if necessary):

   ```sh
   make run AUTH_USER=myuser AUTH_PASS=mypass
   ```

1. Scrape the metrics exposed by the exporter:

   ```sh
   curl -s http://localhost:10123/metrics | grep meinberg_ltos
   ```

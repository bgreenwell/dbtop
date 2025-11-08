# db-top

`db-top` is an interactive TUI (terminal user interface) dashboard for monitoring a Databricks workspace, inspired by tools like `htop` (for processes) and `k9s` (for Kubernetes). It provides a "single pane of glass" for real-time activity, saving developers and admins from constantly clicking through the web UI.

## Motivation

The Databricks web UI is powerful but fragmented. To debug a failed job, a developer might click between the Jobs tab, the Cluster tab, and the log viewer. `db-top` compresses this entire workflow into a single, fast, terminal-native application.

## Features

*   **Multi-View Dashboard:** Navigate between different views (Home, Warehouses, Jobs, Clusters) using simple keybindings.
*   **Real-time Monitoring:** Automatically refreshes data from the Databricks API.
*   **Warehouses View:** Lists your Databricks SQL Warehouses with their state, size, and creator.
*   **Jobs View:** Lists recent job runs. Provides on-demand fetching of job run status.
*   **Clusters View:** Lists all-purpose clusters with their state, uptime, owner, and estimated cost per hour.
*   **Home View:** A summary dashboard showing active clusters, job runs, and running SQL queries.
*   **Dynamic Layout:** Resizes gracefully with your terminal window.
*   **Consistent Styling:** Uses `charmbracelet/lipgloss` for a modern, themed terminal experience.

## Tech Stack

*   **Language:** Go
*   **TUI Framework:** [`charmbracelet/bubbletea`](https://github.com/charmbracelet/bubbletea) (Elm-inspired architecture)
*   **TUI Components:** [`charmbracelet/bubbles`](https://github.com/charmbracelet/bubbles) (for tables) and [`charmbracelet/lipgloss`](https://github.com/charmbracelet/lipgloss) (for styling)
*   **Databricks API:** [`databricks-sdk-go`](https://github.com/databricks/databricks-sdk-go) (the official SDK)

## Installation

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/bgreenwell/dbtop.git
    cd dbtop
    ```
2.  **Install Go dependencies:**
    ```bash
    go mod tidy
    ```

## Databricks Authentication

`db-top` does not handle authentication directly. It leverages the `databricks-sdk-go`'s default behavior, which automatically reads credentials from:

*   The `~/.databrickscfg` file.
*   Environment variables (`DATABRICKS_HOST`, `DATABRICKS_TOKEN`).

**Recommended Setup (`~/.databrickscfg`):**

1.  Create a file named `.databrickscfg` in your home directory (`~`).
2.  Add your Databricks host and Personal Access Token (PAT) to the file:

    ```ini
    [DEFAULT]
    host  = https://<your-workspace-url>
    token = <your-personal-access-token>
    ```
    *   Replace `<your-workspace-url>` with the URL of your Databricks workspace (e.g., `https://dbc-xxxxxxxx-xxxx.cloud.databricks.com`).
    *   Replace `<your-personal-access-token>` with a PAT generated from your Databricks user settings. Ensure this token has sufficient permissions to read clusters, jobs, and SQL warehouses.

## Usage

To run the application:

```bash
go run .
```

### Keybindings

*   `q` or `Ctrl+C`: Quit the application.
*   `h`: Switch to the Home view (summary dashboard).
*   `w`: Switch to the Warehouses view.
*   `j`: Switch to the Jobs view.
*   `c`: Switch to the Clusters view.
*   `r`: Manually refresh the data in the current view.
*   `d` (in Jobs view): Fetch and display the detailed status for the selected job run.
*   Arrow Keys (in table views): Navigate through table rows.

## Project Structure

```
/db-top
├── main.go                 # Entry point: initializes and runs the main bubbletea model
├── /model                  # Core TUI logic (Model-Update-View)
│ ├── model.go              # Main model (the "router" that holds sub-models)
│ ├── clusters.go           # Model, Update, View for the Clusters tab
│ ├── jobs.go               # Model, Update, View for the Jobs tab
│ ├── warehouses.go         # Model, Update, View for the Warehouses tab
│ └── home.go               # Model, Update, View for the Home dashboard
├── /dbx                    # All Databricks API call logic
│ ├── client.go             # (Planned) Initializes the Databricks client
│ ├── clusters.go           # Funcs like GetClusters()
│ ├── jobs.go               # Funcs like GetJobRuns(), GetSingleJobRun()
│ ├── queries.go            # Funcs like GetRunningQueries()
│ └── warehouses.go         # Funcs like GetWarehouses()
├── /components             # Reusable TUI components
│ ├── theme.go              # Global styling and color palette
│ ├── statusbar.go          # (Planned) A shared status bar for messages and errors
│ ├── table.go              # (Planned) A wrapper around the bubbles/table component
│ └── modal.go              # (Planned) A pop-up modal for logs or errors
└── go.mod
```

## Development Best Practices & Principles

1.  **Strictly Follow The Elm Architecture (Model-Update-View):**
    *   The `Model` holds all state.
    *   The `Update` function is the *only* place state is changed, based on `tea.Msg`.
    *   The `View` function *only* reads from the model and returns a `string`.
2.  **NEVER Block the `Update` or `View` Functions:**
    *   All API calls must be asynchronous. They must be wrapped in a `tea.Cmd` that, when complete, returns a `tea.Msg` (e.g., `clustersLoadedMsg{...}` or `errorMsg{...}`).
    *   Use `tea.Tick` to create timer-based "refresh" commands that poll the APIs.
3.  **Separate API Logic from TUI Logic:**
    *   The `model` directory should *not* know about the `databricks-sdk-go`.
    *   The `model` should call functions from the `/dbx` directory, which *return* `tea.Cmd`s. This keeps the TUI logic clean and testable.
4.  **Errors are `tea.Msg`s:** Do not `panic` or `log.Fatal`. API errors should be caught in the `/dbx` layer, wrapped in an `errorMsg`, and sent to the `Update` loop. The main model will then display this error in the `statusbar`.

## Future Enhancements

*   **Implement remaining core interactions:**
    *   For Clusters: `(t)`erminate, `(r)`estart, `(d)`escribe (show full JSON), `(l)`ogs.
    *   For Warehouses: `(k)`ill a selected query, `(d)`escribe (show full SQL text).
    *   For Jobs: `(l)`ogs for failed tasks.
*   **Refine UI/UX:** Add spinners for loading states, improve error display, implement a global status bar component.
*   **Configuration:** Allow users to configure refresh intervals, default view, etc.
*   **Filtering and Sorting:** Add interactive filtering and sorting capabilities to table views.

## Contributing

Contributions are welcome! Please feel free to open issues or pull requests.

## 1. Project Background

**Project Name:** `db-top`

**The 60-second Pitch:** `db-top` is an interactive TUI (terminal user interface) dashboard for monitoring a Databricks workspace, inspired by tools like `htop` (for processes) and `k9s` (for Kubernetes). It provides a "single pane of glass" for real-time activity, saving developers and admins from constantly clicking through the web UI.

**Problem This Solves:** The Databricks web UI is powerful but fragmented. To debug a failed job, a developer might click between the Jobs tab, the Cluster tab, and the log viewer. `db-top` compresses this entire workflow into a single, fast, terminal-native application.

## 2. High-Level Goals & Features

The application will be modal, with keybindings to switch between views.

* **Home View (Default):** A summary dashboard showing:
    * List of *your* running clusters.
    * List of *all* `RUNNING` or `PENDING` job runs.
    * List of *your* recent `RUNNING` SQL queries.
* **Clusters View (`c`):**
    * A sortable, filterable list of all-purpose clusters.
    * **Key columns:** `Name`, `State`, `Uptime`, `Node_Type`, `Workers`, `Owner`.
    * **Killer Feature:** An `Est. Cost/Hr` column (calculated in-app).
    * **Keybindings:** `(t)`erminate, `(r)`estart, `(d)`escribe (show full JSON), `(l)`ogs.
* **Jobs View (`j`):**
    * A list of recent job *runs* (not definitions).
    * **Key columns:** `Job_Name`, `Run_ID`, `Status`, `Duration`.
    * When a run is selected, a "Tasks" pane shows its constituent tasks.
    * **Killer Feature:** Select a `FAILED` task and press `(l)` to *immediately* fetch and display its `stderr`/`stdout` logs in a TUI modal.
* **Warehouses View (`w`):**
    * A list of all running SQL queries from the Query History API.
    * **Keybindings:** `(k)`ill a selected query, `(d)`escribe (show full SQL text).

## 3. Tech Stack & Libraries

* **Language:** **Go**
* **TUI Framework:** **`charm/bubbletea`**. This is the core of the project. We will follow its Elm-inspired architecture (Model-Update-View).
* **TUI Components:** `charm/bubbles` (for table, spinner, viewport) and `charm/lipgloss` (for styling).
* **Databricks API:** **`databricks-sdk-go`** (the official SDK).
* **Authentication:** The app will *not* handle auth. It will leverage the `databricks-sdk-go`'s default behavior, which automatically reads the `~/.databrickscfg` file or environment variables (`DATABRICKS_HOST`, `DATABRICKS_TOKEN`).

## 4. Key Components & Directory Structure

/db-top
├── main.go # Entry point: initializes and runs the main bubbletea model
├── /model # Core TUI logic (Model-Update-View)
│ ├── model.go # Main model (the "router" that holds sub-models)
│ ├── clusters.go # Model, Update, View for the Clusters tab
│ ├── jobs.go # Model, Update, View for the Jobs tab
│ ├── warehouses.go # Model, Update, View for the Warehouses tab
│ └── home.go # Model, Update, View for the Home dashboard
├── /dbx # All Databricks API call logic
│ ├── client.go # Initializes the Databricks client
│ ├── clusters.go # Funcs like GetClusters(), TerminateCluster()
│ ├── jobs.go # Funcs like GetJobRuns(), GetRunLogs()
│ └── queries.go # Funcs like GetRunningQueries(), KillQuery()
├── /components # Reusable TUI components
│ ├── statusbar.go # A shared status bar for messages and errors
│ ├── table.go # A wrapper around the bubbles/table component
│ └── modal.go # A pop-up modal for logs or errors
└── go.mod
## 5. Development Best Practices & Principles

1.  **Strictly Follow The Elm Architecture (Model-Update-View):**
    * The `Model` holds all state.
    * The `Update` function is the *only* place state is changed, based on `tea.Msg`.
    * The `View` function *only* reads from the model and returns a `string`.
2.  **NEVER Block the `Update` or `View` Functions:**
    * All API calls must be asynchronous. They must be wrapped in a `tea.Cmd` that, when complete, returns a `tea.Msg` (e.g., `clustersLoadedMsg{...}` or `errorMsg{...}`).
    * Use `tea.Tick` to create timer-based "refresh" commands that poll the APIs.
3.  **Separate API Logic from TUI Logic:**
    * The `model` directory should *not* know about the `databricks-sdk-go`.
    * The `model` should call functions from the `/dbx` directory, which *return* `tea.Cmd`s. This keeps the TUI logic clean and testable.
4.  **Errors are `tea.Msg`s:** Do not `panic` or `log.Fatal`. API errors should be caught in the `/dbx` layer, wrapped in an `errorMsg`, and sent to the `Update` loop. The main model will then display this error in the `statusbar`.


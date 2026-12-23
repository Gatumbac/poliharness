# Your first session with Poli

[Install Poli](distribution.md#install-or-update) · [Command reference](commands.md) · [All guides](README.md)

The interface is in Spanish. The screenshots below show the installed v0.1.0 terminal with real coursework shown by permission and a fictional draft. Your courses, provider and results will vary.

## 1. Try a sample proposal offline

Run `poli demo` for a scripted exchange about a research proposal. Open `poli` to read the [terms](terms-of-use.md) and [privacy policy](privacy.md), then connect Aula Virtual Espol or skip setup. You can skip AI setup.

Use `poli --plain` for numbered menus. In the full-screen interface, press **Tab** to switch between the editor and menu, **Enter** to select and **Esc** to go back.

## 2. Choose your connections

Open `/connections`. The two connections work independently.

- **Aula Virtual Espol** loads your courses, assignments and rubrics. Poli sends your personal token directly to Aula Virtual Espol for read-only access. It does not send that credential to PoliHarness servers or AI providers. Enter it only at the hidden prompt. Never enter your institutional password.
- **Proveedor de IA** lets you choose Gemini, OpenRouter or DeepSeek and a model. You need your own API key. External conversations may incur charges, even with sample coursework.

<img src="screenshots/connections.png" width="720" alt="Connections menu showing separate controls for Aula Virtual Espol and DeepSeek">

Use a temporary connection on a shared computer. Saved keys and tokens are stored unencrypted. Removing them locally does not revoke them at the provider. See [account commands](commands.md#individual-espol-access).

## 3. Find an assignment

Open the task list and press **F** to filter by course or status. Check the coverage message before relying on the list. If a course could not load, its assignments may be missing.

<img src="screenshots/tasks.png" width="900" alt="Upcoming assignments with due dates and status">

For a quick check in your shell, run `poli week`. To explicitly use synthetic data, run `poli week --source demo`. Neither command calls an AI model.

## 4. Connect a folder to the assignment

Start `poli` in the folder containing your work. Type `/link`, search by title or course and confirm the assignment. Use `/links` to inspect associations or `/unlink` to remove one.

<img src="screenshots/link.png" width="900" alt="Assignment search for the current project folder">

A link helps Poli find the assignment next time. It grants no permission to read or send your files. See [folder scopes and inherited links](workspace.md#interactive-links).

## 5. Decide what to share

Use `/context` to select the task. Ask a question about the instructions or request a formal assessment with `/review`. Check the destination, model, folder and permitted paths in the prompt.

<img src="screenshots/permission.png" width="720" alt="Review approval showing the entire Proyecto folder, the provider and three permission choices">

| Choice | Effect |
| --- | --- |
| Cancelar | Cancel the request. |
| Solo actividad | Discuss the task and rubric without granting access to local files. |
| Actividad y carpeta | Allow reads and disclosure of excerpts within the displayed scope for this conversation. |

A formal assessment of your draft needs file access. Approval also covers follow-up messages and changes within the authorized scope. Use `/status` to inspect it and `/new` to start a separate conversation.

## 6. Check the evidence and revise

The activity log shows which operations ran. This assignment had no rubric. DeepSeek used the instructions to evaluate a fictional data pipeline. Poli consulted the assignment, listed files and read `draft.md`.

<img src="screenshots/review.png" width="720" alt="Completed review with one pending finding and one unverified criterion">

Open `/report`, select a criterion and press **Enter**. Compare the cited lines with your draft. An unverified criterion means Poli lacked enough evidence to decide. Check the source before making changes.

| Criteria | Selected evidence |
| --- | --- |
| ![Two requirements from the assignment instructions](screenshots/report.png) | ![Evidence in lines 1–12 of draft.md](screenshots/evidence.png) |

Opening the report is local. After editing your draft, run `/review` again for a fresh assessment. This sends a new request to your provider. See [review commands](commands.md#interactive-review) and [evidence rules](review.md).

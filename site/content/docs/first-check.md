# Your first check

Find an error in a Ferro project, fix it and prove that it is fixed.

## Open the project

```sh
cd your-project
ferro-tui .
```

The first time, it asks which assistant to use. Choose **Offline** to work without one. You can [change this later](agents).

## Run the check

1. Press **F4** for Tools. **Check project** is already selected.
2. Press **Enter**.

The result appears on the right. Ours was:

```text
▌ src/main.ferro:1:1
  type mismatch in function return
```

Press **r** to switch between the errors and the full output.

> The compiler gives the place as precisely as it can. In our project it named `src/main.ferro`, but the mistake was in `src/cart.ferro`. If the line looks fine, read the functions it uses.

## Open the error

Select the error with the arrow keys and press **Enter**. The source opens at that line.

## Fix it

Change the file in your editor. You can also ask an agent to [propose the change](review).

## Check again

Press **Ctrl+T**. When the project is right, it says:

```text
Checks passed.
```

## Look back

Press **F7** for your last five runs. The failed check is marked **Stale**, because the project changed after it ran.

## Tests and builds

**Run tests** and **Build project** are in the same list. Both ask you to confirm. Tests run your project’s code, and a build writes a file named `ferro-app`.

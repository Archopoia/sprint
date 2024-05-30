# Prompt for the file to add. If "." push all
# read -p "Enter what to push: " files_to_add

# Prompt for the commit message
# read -p "Enter  commit message: " commit_message
#add $files_to_add & $commit_message to add & commit

# Path to your VS Code workspace or project folder
WORKSPACE_PATH="/home/hullivan/sprint"

# Open VS Code in the workspace directory and run the "Save All Files" task
code --folder-uri "$WORKSPACE_PATH" --command workbench.action.tasks.runTask --args "Save All Files"

# Wait for a moment to ensure all files are saved
sleep 2

# Navigate to the workspace directory
cd "$WORKSPACE_PATH"

# Add all changes to git
git add .

# Commit the changes with a message
git commit -m "auto acp"

# Push the changes to the remote repository
git push
# Prompt for the file to add. If "." push all
read -p "Enter what to push: " files_to_add

# Prompt for the commit message
read -p "Enter  commit message: " commit_message

git add $files_to_add
git commit -m "$commit_message"
git push

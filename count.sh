# Find all files in the current directory and subdirectories
# Pass the files to wc -l to count the total number of lines
# Use wc to count the number of lines in all files in the current directory
find . -type f -exec wc -l * | awk '{total += $1} END {print total}'

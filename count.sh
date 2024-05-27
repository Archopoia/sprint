# `find . -print | wc -l` counts the total number of files and directories
# `expr` to calculate
# `echo -e` allows for \t (horizontal tab) and \v (vertical tab)

# Store the count of files and directories
count=$(find . -print | wc -l)

# x5
multiplied_count=$(expr $count \* 5)

# Print the result as usage
echo -e "\t\vTotal files * 5: $multiplied_count\v"
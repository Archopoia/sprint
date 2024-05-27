# `find . -print | wc -l` counts the total number of files and directories
# `xargs` executes a command with the output of `wc -l` as an argument
# `expr` is used to evaluate the arithmetic expression
# `echo -e` allows for interpretation of escape sequences like \t (horizontal tab) and \v (vertical tab)

# Store the count of files and directories
count=$(find . -print | wc -l)

# Multiply the count by 5
multiplied_count=$(expr $count \* 5)

# Print the result with the specified format
echo -e "\t\vTotal files * 5: $multiplied_count\v"
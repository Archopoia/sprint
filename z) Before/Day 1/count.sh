# `find . -print | wc -l` Find all files and directories (.), print them, and then count every line printed
# `expr` displays the output but could have put ((count \*)) instead
# `echo -e` allows for \t (horizontal tab) and \v (vertical tab)

# Store the count of files and directories
# Variable = count, $ means it's going to be accessed
count=$(find . -print | wc -l)

# x5 using \*, recalling count via $
multiplied_count=$(expr $count \* 5)

# Print the result as usage
echo -e "\t\vTotal files * 5: $multiplied_count\v"
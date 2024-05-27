# Find everything starting with 'a', files ending with 'z', and files starting with 'z' and ending with 'a'
#\(\) remove () as character and instead to make them taking it all
#-name to find the letters
#-0 Logical OR operator. If the previous condition (-name 'a*') is not true, find evaluates the next condition.
find . \( -name 'a*' -o -name '*z' -o -name 'z*a' \) -print
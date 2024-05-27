#touch = create file
touch a
touch '!'
touch '\\'
touch '"'
#mkdir = create dir
mkdir '`'
#copy X to Y
cp '!' '`'


# Check the value of the environment variable MOVE_A
if [ "$MOVE_A" == "yes" ]; then
    # mv = Move the file 'a' into the '`' directory
    mv a '`'
elif [ "$MOVE_A" == "no" ]; then
    # rm = Remove the file (-f) 'a'
    rm -f a
else
    # Do nothing if MOVE_A is unset or has any other value
    echo "Variable MOVE_A unrecognized."
fi #fi = if's end
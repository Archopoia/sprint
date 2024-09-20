package sprint;

import java.util.List;

public class ListManipulator {

    public List<String> manipulateList(List<String> list) {
        // Handle empty list gracefully
        if (list.isEmpty()) {
            list.add("first"); // Add "first" to the empty list
            list.add("The size of the list is " + list.size()); // Add size message
            list.add("last"); // Add "last" to the end
            return list;
        }

        // Remove the last element
        list.remove(list.size() - 1);

        // Set the new last element to the size message
        list.add("The size of the list is " + list.size());

        // Add "last" to the end of the list
        list.add("last");

        // Set the first element to "first"
        list.set(0, "first");

        return list;
    }
}

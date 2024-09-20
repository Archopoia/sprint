package sprint;

import java.util.List;

public class ListManipulator {

    public List<String> manipulateList(List<String> list) {
        if (!list.isEmpty()) {
            // Remove the last element
            list.remove(list.size() - 1);

            // Check if the list is not empty after removal to avoid
            // IndexOutOfBoundsException
            if (!list.isEmpty()) {
                // Set the new last element with the size info
                list.set(list.size() - 1, "The size of the list is " + list.size());
            }
        }

        // Add "last" to the end of the list
        list.add("last");

        // Set the first element to "first"
        if (!list.isEmpty()) {
            list.set(0, "first");
        }

        return list;
    }
}

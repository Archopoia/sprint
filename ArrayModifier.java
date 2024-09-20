package sprint;

import java.util.ArrayList;

public class ArrayModifier {
    public static ArrayList<Double> removeElementsBetween(ArrayList<Double> list, int index1, int index2) {
        // Handle empty list case
        if (list.isEmpty()) {
            return list; // Return the empty list as is
        }

        // Swap indices if index1 is greater than index2
        if (index1 > index2) {
            int temp = index1;
            index1 = index2;
            index2 = temp;
        }

        // Adjust index1 if it's out of bounds
        if (index1 < 0) {
            index1 = 0;
        }

        // Adjust index2 if it's out of bounds
        if (index2 >= list.size()) {
            index2 = list.size() - 1;
        }

        // If index1 is equal to index2, remove only the element at index1
        if (index1 == index2) {
            list.remove(index1);
        } else {
            // Remove elements between index1 and index2 (inclusive of index1, exclusive of index2)
            list.subList(index1, index2 + 1).clear(); // Corrected to include index2
        }

        return list;
    }
}

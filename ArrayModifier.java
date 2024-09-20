package sprint;

import java.util.ArrayList;

public class ArrayModifier {
    public static ArrayList<Double> removeElementsBetween(ArrayList<Double> list, int index1, int index2) {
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

        // Remove elements between index1 and index2 (inclusive of index1, exclusive of index2)
        list.subList(index1, index2 + 1).clear(); // Updated to include index2
        return list;
    }
}

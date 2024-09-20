package sprint;

import java.util.ArrayList;

public class ArrayModifier {
    public static ArrayList<Double> removeElementsBetween(ArrayList<Double> list, int index1, int index2) {
        if (index1 > index2) {
            int temp = index1;
            index1 = index2;
            index2 = temp;
        }
        
        if (index1 < 0) {
            index1 = 0;
        }
        
        if (index2 >= list.size()) {
            index2 = list.size() - 1;
        }
        
        list.subList(index1, index2).clear();
        
        return list;
    }
}

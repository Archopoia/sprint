package sprint;

import java.util.List;

public class ListManipulator {

    public List<String> manipulateList(List<String> list) {
        if (list.isEmpty()) {
            return list;
        }

        list.remove(list.size() - 1);
        list.add("The size of the list is " + list.size());
        list.add("last");
        list.set(0, "first");

        return list;
    }
}

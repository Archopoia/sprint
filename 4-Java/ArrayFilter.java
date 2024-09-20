package sprint;

public class ArrayFilter {

    public int[][] filterBySum(int[][] array, int value) {
        int[][] filteredArray = new int[array.length][];
        int count = 0;

        for (int i = 0; i < array.length; i++) {
            int sum = 0;
            for (int j = 0; j < array[i].length; j++) {
                sum += array[i][j];
            }
            if (sum >= value) {
                filteredArray[count] = array[i];
                count++;
            }
        }

        int[][] resultArray = new int[count][];
        for (int i = 0; i < count; i++) {
            resultArray[i] = filteredArray[i];
        }

        return resultArray;
    }
}

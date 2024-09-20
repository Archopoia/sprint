```java
package sprint;

public class ArrayAdder {
    public static int[] concatArrays(int[] arr1, int[] arr2) {
        int[] result = new int[arr1.length + arr2.length];
        int index = 0;

        for (int num : arr1) {
            result[index] = num;
            index++;
        }

        for (int num : arr2) {
            result[index] = num;
            index++;
        }

        return result;
    }
}
```

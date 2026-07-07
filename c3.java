public class AtomicExample {

    private final AtomicInteger counter = new AtomicInteger();

    public void increment() {

        int value = counter.get();

        value++;

        counter.set(value);
    }
}
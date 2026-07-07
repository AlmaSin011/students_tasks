public class Inventory {

    private final AtomicInteger stock = new AtomicInteger(1);

    public boolean buy() {

        if (stock.get() > 0) {
            stock.decrementAndGet();
            return true;
        }

        return false;
    }
}
public class DeadlockExample {

    private final Object lockA = new Object();
    private final Object lockB = new Object();

    public void first() {

        synchronized (lockA) {

            sleep();

            synchronized (lockB) {

            }
        }
    }

    public void second() {

        synchronized (lockB) {

            sleep();

            synchronized (lockA) {

            }
        }
    }

    private void sleep() {
        try {
            Thread.sleep(100);
        } catch (InterruptedException ignored) {
        }
    }
}
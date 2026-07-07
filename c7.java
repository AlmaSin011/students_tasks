ConcurrentHashMap<String, Integer> map = new ConcurrentHashMap<>();

public void increment(String key) {

    Integer value = map.get(key);

    if (value == null) {
        map.put(key, 1);
    } else {
        map.put(key, value + 1);
    }
}
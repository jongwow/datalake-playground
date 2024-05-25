package com.jongwow.flinkapp.config;

import java.util.Map;
import java.util.TreeMap;

public class KafkaConnectorConfig {
    private Map<String, String> config = new TreeMap<>();
    public void setKafkaConfig(String key, String value) {
        config.put(key, value);
    }

    public String getBootstrapServers(){
        return config.get("boot-strap-server")
    }

}

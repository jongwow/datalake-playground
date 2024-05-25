package com.jongwow.flinkapp;

import com.jongwow.flinkapp.config.KafkaConnectorConfig;
import org.apache.flink.connector.kafka.source.KafkaSource;
import org.apache.flink.streaming.api.environment.StreamExecutionEnvironment;
import org.apache.flink.table.api.bridge.java.StreamTableEnvironment;

public class KafkaToIceberg {
    public static void main(String[] args) throws Exception{
        final StreamExecutionEnvironment env = StreamExecutionEnvironment.getExecutionEnvironment();
        final StreamTableEnvironment tableEnv = StreamTableEnvironment.create(env);
        KafkaConnectorConfig kafkaConnectorConfig = new KafkaConnectorConfig();

        kafkaConnectorConfig.getBootstrapServers()

        KafkaSource<String> source = KafkaSource.builder()
                .setBootstrapServers()
    }
}

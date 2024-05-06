package com.jongwow.flinkapp.sql;

public class TableColumn {
    private String name;
    private String dataType;
    private String metadata;


    public String build(){
        return "`" + name + "` " + dataType + (metadata != null ? " METADATA " + metadata : "");
    }
}

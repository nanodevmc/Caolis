package com.caolis.android.data;

import static org.junit.Assert.assertTrue;

import org.junit.Test;

public class ArchiveQueryTest {
    @Test public void sharedGoCoreExportsArchiveSearchAndQueryEntryPoints() throws Exception {
        var methods = Class.forName("com.caolis.core.Core", false, getClass().getClassLoader()).getMethods();
        assertTrue("Go core must expose shared archive query rules", hasMethod(methods, "buildArchiveQuery"));
        assertTrue("Go core must expose shared archive search", hasMethod(methods, "searchArchiveJSON"));
    }

    private static boolean hasMethod(java.lang.reflect.Method[] methods, String name) {
        for (var method : methods) if (method.getName().equals(name)) return true;
        return false;
    }
}

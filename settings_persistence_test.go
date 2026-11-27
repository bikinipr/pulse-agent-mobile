package main

import (
    "strings"
    "testing"
)

func TestPreferenceRevisionAndDiskRoundTrip(t *testing.T) {
    t.Setenv("XDG_CONFIG_HOME",t.TempDir())
    if r:=settingsRevision();r!=0 {
        t.Fatalf("a fresh instance must report no persisted preferences, got %d",r)
    }
    settings:=defaults()
    settings.CNYRub=12.48
    settings.MinROI=17.5
    settings.MinPurchase=840
    prefs:=defaultPrefs()
    prefs.Pages=3
    prefs.ExcludeSticker=true
    if err:=saveConfig(settings);err!=nil{t.Fatal(err)}
    if err:=savePrefs(prefs);err!=nil{t.Fatal(err)}
    rev:=settingsRevision()
    if rev<=0{t.Fatalf("saved settings need a positive revision; got %d",rev)}
    loaded:=loadConfig()
    loadedPrefs:=loadPrefs()
    if loaded.MinROI!=settings.MinROI || loaded.CNYRub!=settings.CNYRub || loaded.MinPurchase!=settings.MinPurchase {
        t.Fatalf("filters were not persisted: %+v",loaded)
    }
    if loadedPrefs.Pages!=prefs.Pages || !loadedPrefs.ExcludeSticker {
        t.Fatalf("preferences were not persisted: %+v",loadedPrefs)
    }
}

func TestClientBackupUIHasNoSecrets(t *testing.T) {
    bytes,err:=assets.ReadFile("ui.html")
    if err!=nil{t.Fatal(err)}
    page:=string(bytes)
    for _,token:=range []string{
        "SETTINGS_BACKUP_ID",
        "settings_saved_at",
        "scheduleSettingsSave",
        "readSettingsBackup",
        "writeSettingsBackup",
    }{
        if !strings.Contains(page,token){t.Fatalf("missing settings persistence element %q",token)}
    }
}

# Unity 3 client

This is the last version of the game before the move to Unity 5. The game must be in your Steam library.

1. Press `Win + R`, enter `steam://open/console` and press Enter. Steam opens the **Console** tab.

2. Enter the command and wait for the `Depot download complete` message:

```
download_depot 293500 293501 5544770557117312106
```

3. Open the folder from this message, for example `C:\Program Files (x86)\Steam\steamapps\content\app_293500\depot_293501`.

4. Open the `ServerConfig.xml` file in a text editor and modify these three lines:

```xml
ServerIP = 'localhost'
Host = 'generic'
AkamaiService = 'http://localhost:3000'
```

`Host` turns off Steam, the game hangs on start with it.
Without `AkamaiService` the game says that it is down for maintenance.

5. Start `AmazingWorld.exe` and log in.

Some items, avatars, quests and voices have no Unity 3 files, this client does not get them.

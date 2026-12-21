PLANT FLOOR    Windows 11 x64    Preview candidate

Extract the entire ZIP into an empty folder. You can launch PlantFloor.exe here.
For a per-user installation run Setup.exe. It checks WebView2 and writes to
%LOCALAPPDATA%\Programs\PlantFloor. Open that folder and run PlantFloor.exe.
Run Setup.exe again from a newly extracted version to upgrade a closed game.
To uninstall run .\Setup.exe -remove in the extracted folder. Saves stay in
%APPDATA%\PlantFloor\Saves. Keep a backup of this folder with the game closed.
For a portable installation remove the extracted game folder when done.

The game needs Microsoft Edge WebView2 Evergreen x64 and a Direct3D driver
supporting WebGL 2. Update the graphics driver if the 3D scene is unavailable.
Install the WebView2 standalone runtime if missing. No server or local AI is
required. The optional local tone setting uses a loopback endpoint only.

Choose products, name a plant, then follow Guide. In a rescue choose a policy
and finish the shift. Saved games always open paused. Use Save copy to fork.
If the latest checkpoint fails validation choose Recover. Existing format 1
files get an adjacent .v1.bak on migration. To restore, close Plant Floor,
move the damaged file aside and copy the backup to the original UUID.sqlite
filename. Keep newer files for a compatible game version.

This unsigned preview is for testing. See Build.txt for the executable digest.

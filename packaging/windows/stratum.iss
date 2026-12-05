#ifndef AppVersion
  #define AppVersion "1.0.0"
#endif

#ifndef BinaryPath
  #define BinaryPath "..\..\bin\Stratum-Windows-x64.exe"
#endif

[Setup]
AppId={{8D6E4A21-7C3B-4B9E-A512-3F9B7E410C2A}
AppName=Stratum
AppVersion={#AppVersion}
AppPublisher=Stratum
AppPublisherURL=https://github.com/MannyMor112/TorrentClient
AppSupportURL=https://github.com/MannyMor112/TorrentClient/issues
DefaultDirName={autopf}\Stratum
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputBaseFilename=Stratum-Windows-x64-Setup
SetupIconFile=stratum.ico
UninstallDisplayIcon={app}\stratum.ico
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
CloseApplications=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"

[Files]
Source: "{#BinaryPath}"; DestDir: "{app}"; DestName: "stratum.exe"; Flags: ignoreversion
Source: "stratum.ico"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\NOTICE"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\Stratum"; Filename: "{app}\stratum.exe"; IconFilename: "{app}\stratum.ico"
Name: "{autodesktop}\Stratum"; Filename: "{app}\stratum.exe"; IconFilename: "{app}\stratum.ico"; Tasks: desktopicon

[Run]
Filename: "{app}\stratum.exe"; Description: "Launch Stratum"; Flags: nowait postinstall skipifsilent

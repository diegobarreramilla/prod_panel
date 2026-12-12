; Instalador de Windows. Se compila con:
;   iscc /DVersion=0.1.0 /DSource=<carpeta con los archivos> prodpanel.iss
#ifndef Version
  #define Version "0.0.0"
#endif
#ifndef Source
  #define Source "..\..\dist"
#endif

[Setup]
AppId={{6E0B0E0C-52C6-4C0F-9C55-5C1C5B1D7A41}
AppName=ProdPanel
AppVersion={#Version}
AppPublisher=ProdPanel
DefaultDirName={autopf}\ProdPanel
DisableProgramGroupPage=yes
DisableDirPage=yes
; Para el usuario actual, sin pedir permisos de administrador.
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.17763
OutputBaseFilename=ProdPanel-Setup
OutputDir=..\..\build
SetupIconFile=prodpanel.ico
UninstallDisplayIcon={app}\prodpanel-ui.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "es"; MessagesFile: "compiler:Languages\Spanish.isl"
Name: "pt"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"
Name: "fr"; MessagesFile: "compiler:Languages\French.isl"
Name: "de"; MessagesFile: "compiler:Languages\German.isl"
Name: "ru"; MessagesFile: "compiler:Languages\Russian.isl"
Name: "ja"; MessagesFile: "compiler:Languages\Japanese.isl"

[CustomMessages]
en.Startup=Open when I sign in
es.Startup=Abrir al iniciar sesión
pt.Startup=Abrir ao iniciar sessão
fr.Startup=Ouvrir à la connexion
de.Startup=Beim Anmelden öffnen
ru.Startup=Открывать при входе в систему
ja.Startup=サインイン時に開く

[Tasks]
Name: "startup"; Description: "{cm:Startup}"

[Files]
Source: "{#Source}\*"; DestDir: "{app}"; Flags: recursesubdirs ignoreversion

[Icons]
; AppUserModelID: Windows only shows notifications from an app it knows; it
; must match notify.AppID in the daemon.
Name: "{autoprograms}\ProdPanel"; Filename: "{app}\prodpanel-ui.exe"; AppUserModelID: "ProdPanel"

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "ProdPanel"; ValueData: """{app}\prodpanel-ui.exe"" --autostart"; Tasks: startup; Flags: uninsdeletevalue
; También si se activó después, desde los ajustes.
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueName: "ProdPanel"; ValueType: none; Flags: uninsdeletevalue

[Run]
Filename: "{app}\prodpanel-ui.exe"; Flags: nowait postinstall; Description: "{cm:LaunchProgram,ProdPanel}"

[UninstallRun]
Filename: "{app}\prodpanel-ui.exe"; Parameters: "--quit"; RunOnceId: "quit"; Flags: runhidden

[Code]
// Al actualizar, cierra el panel: Windows no deja reemplazar un programa en uso.
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Code: Integer;
begin
  if FileExists(ExpandConstant('{app}\prodpanel-ui.exe')) then
    Exec(ExpandConstant('{app}\prodpanel-ui.exe'), '--quit', '', SW_HIDE, ewWaitUntilTerminated, Code);
  Result := '';
end;

// La regla que los ajustes añaden para el teléfono (internal/firewall) solo la
// quita un administrador: se pide permiso únicamente si existe.
procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Code: Integer;
begin
  if CurUninstallStep = usUninstall then
    if Exec(ExpandConstant('{sys}\netsh.exe'), 'advfirewall firewall show rule name="ProdPanel (phone)"', '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0) then
      ShellExec('runas', ExpandConstant('{sys}\netsh.exe'), 'advfirewall firewall delete rule name="ProdPanel (phone)"', '', SW_HIDE, ewWaitUntilTerminated, Code);
end;

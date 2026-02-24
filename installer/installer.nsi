; Clanker Installer Script
; Requires NSIS 3.0+

!include "MUI2.nsh"
!include "nsServiceManager.nsh"

; General settings
Name "Clanker"
OutFile "ClankerInstaller.exe"
InstallDir "$PROGRAMFILES\Clanker"
RequestExecutionLevel admin

; Modern UI settings
!define MUI_ABORTWARNING
!define MUI_ICON "installer_icon.ico"
!define MUI_UNICON "installer_icon.ico"

; Pages
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "LICENSE"
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

; Uninstall pages
!insertmacro MUI_UNPAGE_WELCOME
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_UNPAGE_FINISH

; Language
!insertmacro MUI_LANGUAGE "English"

; Installer section
Section "Clanker (required)" SecMain
    SetOutPath "$INSTDIR"
    
    ; Copy files
    File "clanker.exe"
    File "config.example.json"
    File "LICENSE"
    File "README.md"
    
    ; Create config directory
    SetOutPath "$APPDATA\Clanker"
    
    ; Copy default config if it doesn't exist
    IfFileExists "$APPDATA\Clanker\config.json" ConfigExists
        File "config.example.json"
        Rename "$APPDATA\Clanker\config.example.json" "$APPDATA\Clanker\config.json"
    ConfigExists:
    
    ; Create log directory
    SetOutPath "$APPDATA\Clanker\logs"
    
    ; Install service
    SetOutPath "$INSTDIR"
    nsSCM::Install /NOUNLOAD "Clanker" "Clanker App Monitor" "Auto" "$INSTDIR\clanker.exe" ""
    
    ; Start service
    nsSCM::Start /NOUNLOAD "Clanker"
    
    ; Create uninstaller
    WriteUninstaller "$INSTDIR\Uninstall.exe"
    
    ; Create Start Menu shortcut
    CreateDirectory "$SMPROGRAMS\Clanker"
    CreateShortCut "$SMPROGRAMS\Clanker\Uninstall.lnk" "$INSTDIR\Uninstall.exe"
    
    ; Registry entry for uninstall
    WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\Clanker" \
        "DisplayName" "Clanker"
    WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\Clanker" \
        "UninstallString" "$INSTDIR\Uninstall.exe"
    WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\Clanker" \
        "DisplayVersion" "1.0.0"
    WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\Clanker" \
        "Publisher" "Clanker"
SectionEnd

; Uninstaller section
Section "Uninstall"
    ; Stop service
    nsSCM::Stop /NOUNLOAD "Clanker"
    
    ; Remove service
    nsSCM::Remove /NOUNLOAD "Clanker"
    
    ; Remove files
    RMDir /r "$INSTDIR"
    
    ; Remove Start Menu shortcut
    RMDir /r "$SMPROGRAMS\Clanker"
    
    ; Remove registry entry
    DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\Clanker"
    
    ; Note: Config and log files are preserved in $APPDATA\Clanker
    ; To remove them, uncomment the following line:
    ; RMDir /r "$APPDATA\Clanker"
SectionEnd

; Function to check if service is running
Function IsServiceRunning
    nsSCM::GetStatus /NOUNLOAD "Clanker"
    Pop $0
    ; $0 contains service status
FunctionEnd

Unicode true
!include "MUI2.nsh"
!include "x64.nsh"

!ifndef BINARY
  !error "Define BINARY with the Caolis executable path"
!endif
!ifndef OUTPUT
  !error "Define OUTPUT with the installer path"
!endif
!ifndef APP_VERSION
  !error "Define APP_VERSION from version.txt"
!endif
!ifndef APP_VERSION_QUAD
  !error "Define APP_VERSION_QUAD from version.txt"
!endif

!define BRAND_DIR "${__FILEDIR__}\assets"
!define ICON_FILE "${__FILEDIR__}\..\internal\app\ui\assets\caolis.ico"
!ifdef QA_ROOT
  !ifndef QA_KEY
    !error "QA_KEY is required for installer testing"
  !endif
  !define UNINSTALL_KEY "${QA_KEY}"
!else
  !define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Caolis"
!endif

Var DesktopFolder
Var StartMenuFolder

Name "Caolis"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\Caolis"
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetCompressorDictSize 32
SetDatablockOptimize on
ShowInstDetails show
ShowUninstDetails show

VIProductVersion "${APP_VERSION_QUAD}"
VIAddVersionKey "ProductName" "Caolis"
VIAddVersionKey "FileDescription" "Caolis Setup"
VIAddVersionKey "FileVersion" "${APP_VERSION_QUAD}"
VIAddVersionKey "ProductVersion" "${APP_VERSION}"
VIAddVersionKey "LegalCopyright" ""

!define MUI_ICON "${ICON_FILE}"
!define MUI_UNICON "${ICON_FILE}"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_BITMAP "${BRAND_DIR}\caolis-installer-header.bmp"
!define MUI_WELCOMEFINISHPAGE_BITMAP "${BRAND_DIR}\caolis-installer-sidebar.bmp"
!define MUI_UNWELCOMEFINISHPAGE_BITMAP "${BRAND_DIR}\caolis-installer-sidebar.bmp"
!define MUI_ABORTWARNING
!ifndef QA_ROOT
  !define MUI_FINISHPAGE_RUN "$INSTDIR\Caolis.exe"
  !define MUI_FINISHPAGE_RUN_NOTCHECKED
!endif

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_WELCOME
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_UNPAGE_FINISH

!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Russian"

LangString DesktopShortcut ${LANG_ENGLISH} "Desktop shortcut"
LangString DesktopShortcut ${LANG_RUSSIAN} "Ярлык на рабочем столе"
LangString MainComponent ${LANG_ENGLISH} "Caolis application"
LangString MainComponent ${LANG_RUSSIAN} "Приложение Caolis"

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_OK|MB_ICONSTOP "Caolis requires 64-bit Windows."
    Abort
  ${EndIf}
  SetRegView 64
  SetShellVarContext current
  ReadRegStr $0 HKCU "${UNINSTALL_KEY}" "InstallLocation"
  ${If} $0 != ""
    StrCpy $INSTDIR $0
  ${EndIf}
  Call SetInstallerFolders
!ifdef QA_ROOT
  StrCpy $INSTDIR "${QA_ROOT}\app"
  CreateDirectory "$DesktopFolder"
!endif
FunctionEnd

Function SetInstallerFolders
!ifdef QA_ROOT
  StrCpy $DesktopFolder "${QA_ROOT}\desktop"
  StrCpy $StartMenuFolder "${QA_ROOT}\start-menu"
!else
  StrCpy $DesktopFolder "$DESKTOP"
  StrCpy $StartMenuFolder "$SMPROGRAMS\Caolis"
!endif
FunctionEnd

Function un.onInit
  SetRegView 64
  SetShellVarContext current
!ifdef QA_ROOT
  StrCpy $DesktopFolder "${QA_ROOT}\desktop"
  StrCpy $StartMenuFolder "${QA_ROOT}\start-menu"
!else
  StrCpy $DesktopFolder "$DESKTOP"
  StrCpy $StartMenuFolder "$SMPROGRAMS\Caolis"
!endif
FunctionEnd

Section "$(MainComponent)" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"
  File /oname=Caolis.exe "${BINARY}"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateDirectory "$StartMenuFolder"
  CreateShortcut "$StartMenuFolder\Caolis.lnk" "$INSTDIR\Caolis.exe"
  CreateShortcut "$StartMenuFolder\Uninstall.lnk" "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "Caolis"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\Caolis.exe"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
SectionEnd

Section "$(DesktopShortcut)" SecDesktop
  CreateShortcut "$DesktopFolder\Caolis.lnk" "$INSTDIR\Caolis.exe"
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "DesktopShortcut" 1
SectionEnd

Section "Uninstall"
  StrCpy $0 0
  ReadRegDWORD $0 HKCU "${UNINSTALL_KEY}" "DesktopShortcut"
  ${If} $0 == 1
    Delete "$DesktopFolder\Caolis.lnk"
  ${EndIf}
  Delete "$StartMenuFolder\Caolis.lnk"
  Delete "$StartMenuFolder\Uninstall.lnk"
  RMDir "$StartMenuFolder"
  Delete "$INSTDIR\Caolis.exe"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
SectionEnd

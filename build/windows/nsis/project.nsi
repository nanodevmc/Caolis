Unicode true
SetCompressor /SOLID lzma
SetCompressorDictSize 32

!include "wails_tools.nsh"

VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion "${INFO_PRODUCTVERSION}.0"
VIAddVersionKey "CompanyName" "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "${INFO_PRODUCTNAME} Installer"
VIAddVersionKey "ProductVersion" "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion" "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright" "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName" "${INFO_PRODUCTNAME}"

ManifestDPIAware true
RequestExecutionLevel user

!include "MUI2.nsh"
!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_BITMAP "caolis-installer-header.bmp"
!define MUI_WELCOMEFINISHPAGE_BITMAP "caolis-installer-sidebar.bmp"
!define MUI_ABORTWARNING
!define MUI_LANGDLL_ALLLANGUAGES
!define MUI_LANGDLL_REGISTRY_ROOT "HKCU"
!define MUI_LANGDLL_REGISTRY_KEY "Software\Caolis\Installer"
!define MUI_LANGDLL_REGISTRY_VALUENAME "Language"
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXECUTABLE}"
!define MUI_FINISHPAGE_RUN_TEXT "$(CaolisRunText)"
!define MUI_UNFINISHPAGE_NOAUTOCLOSE

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Russian"

LangString MUI_TEXT_WELCOME_INFO_TEXT ${LANG_ENGLISH} "Install Caolis, your personal music player. Your library and listening preferences stay on this device.$\r$\n$\r$\nClick Next to choose where Caolis should be installed."
LangString MUI_TEXT_WELCOME_INFO_TEXT ${LANG_RUSSIAN} "Установите Caolis — персональный музыкальный плеер. Медиатека и предпочтения останутся на этом устройстве.$\r$\n$\r$\nНажмите «Далее», чтобы выбрать папку установки."
LangString MUI_TEXT_FINISH_INFO_TEXT ${LANG_ENGLISH} "Caolis has been installed. Shortcuts were added to your Desktop and Start Menu."
LangString MUI_TEXT_FINISH_INFO_TEXT ${LANG_RUSSIAN} "Caolis установлен. Ярлыки созданы на рабочем столе и в меню «Пуск»."
LangString CaolisRunText ${LANG_ENGLISH} "Launch Caolis"
LangString CaolisRunText ${LANG_RUSSIAN} "Запустить Caolis"

Name "${INFO_PRODUCTNAME}"
OutFile "..\..\..\bin\${INFO_PROJECTNAME}-${ARCH}-installer.exe"
InstallDir "$LOCALAPPDATA\Programs\${INFO_PRODUCTNAME}"
ShowInstDetails nevershow
ShowUninstDetails nevershow

Function .onInit
  !insertmacro wails.checkArchitecture
  !insertmacro MUI_LANGDLL_DISPLAY
FunctionEnd

Section "Install"
  !insertmacro wails.setShellContext
  !insertmacro wails.webview2runtime
  SetOutPath "$INSTDIR"
  !insertmacro wails.files
  CreateDirectory "$SMPROGRAMS\Caolis"
  CreateDirectory "$DESKTOP"
  CreateShortcut "$SMPROGRAMS\Caolis\Caolis.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}" "" "$INSTDIR\${PRODUCT_EXECUTABLE}" 0
  CreateShortcut "$DESKTOP\Caolis.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}" "" "$INSTDIR\${PRODUCT_EXECUTABLE}" 0
  !insertmacro wails.associateFiles
  !insertmacro wails.associateCustomProtocols
  !insertmacro wails.writeUninstaller
SectionEnd


Section "Uninstall"
  !insertmacro wails.setShellContext
  RMDir /r "$INSTDIR"
  Delete "$SMPROGRAMS\Caolis\Caolis.lnk"
  Delete "$DESKTOP\Caolis.lnk"
  RMDir "$SMPROGRAMS\Caolis"
  !insertmacro wails.unassociateFiles
  !insertmacro wails.unassociateCustomProtocols
  !insertmacro wails.deleteUninstaller
SectionEnd

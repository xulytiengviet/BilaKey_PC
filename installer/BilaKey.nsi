Unicode true
RequestExecutionLevel user
!include "LogicLib.nsh"
!include "x64.nsh"
!include "MUI2.nsh"
!ifndef VERSION
  !error "Pass VERSION from the repository VERSION file."
!endif
Name "BilaKey PC"
OutFile "..\dist\BilaKey-PC-${VERSION}-Setup.exe"
InstallDir "$LOCALAPPDATA\Programs\BilaKeyPC"
SetCompressor /SOLID lzma
ShowInstDetails show
VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "BilaKey PC"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "FileDescription" "Bộ cài BilaKey PC cho Windows"
VIAddVersionKey "LegalCopyright" "Long Ngo"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\BilaKey.exe"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Vietnamese"
!define UNKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\BilaKeyPC"

Section
  SetShellVarContext current
  SetOutPath "$INSTDIR"
  ${If} ${IsNativeARM64}
    File /oname=BilaKey.exe "..\dist\BilaKey-PC-${VERSION}-arm64.exe"
  ${ElseIf} ${RunningX64}
    File /oname=BilaKey.exe "..\dist\BilaKey-PC-${VERSION}-x64.exe"
  ${Else}
    File /oname=BilaKey.exe "..\dist\BilaKey-PC-${VERSION}-x86.exe"
  ${EndIf}
  File "..\LICENSE"
  File "..\THIRD_PARTY_NOTICES.md"
  File /oname=Underthesea-LICENSE.txt "..\internal\restore\LICENSE.txt"
  File /oname=Go-X-LICENSE.txt "..\docs\GO_X_LICENSE.txt"
  File "..\docs\BAMBOO_CORE_MIT_LICENSE.txt"
  CreateShortcut "$SMPROGRAMS\BilaKey PC.lnk" "$INSTDIR\BilaKey.exe"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "${UNKEY}" "DisplayName" "BilaKey PC"
  WriteRegStr HKCU "${UNKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNKEY}" "DisplayIcon" "$INSTDIR\BilaKey.exe"
  WriteRegStr HKCU "${UNKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd

Section "Uninstall"
  SetShellVarContext current
  ReadRegStr $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "BilaKeyPC"
  ${If} $0 == '"$INSTDIR\BilaKey.exe"'
    DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "BilaKeyPC"
  ${EndIf}
  Delete "$SMPROGRAMS\BilaKey PC.lnk"
  Delete "$INSTDIR\BilaKey.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES.md"
  Delete "$INSTDIR\Underthesea-LICENSE.txt"
  Delete "$INSTDIR\Go-X-LICENSE.txt"
  Delete "$INSTDIR\BAMBOO_CORE_MIT_LICENSE.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${UNKEY}"
SectionEnd

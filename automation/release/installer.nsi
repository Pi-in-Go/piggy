; SPDX-License-Identifier: MIT
; makensis /NOCD runs from the extracted source root after payload signing.
Unicode true
Name "Piggy ${VERSION}"
OutFile "installer\PiggySetup.exe"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\Programs\Piggy"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\dev.piingo.piggy"

Page instfiles
UninstPage uninstConfirm
UninstPage instfiles

Section "Piggy"
  SetOutPath "$INSTDIR"
  File "stage\piggy.exe"
  File "stage\piggy-cli.exe"
  File "stage\LICENSE"
  File "stage\NOTICE"
  File "stage\THIRD_PARTY_NOTICES.md"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Piggy.lnk" "$INSTDIR\piggy.exe"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "Piggy"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$SMPROGRAMS\Piggy.lnk"
  Delete "$INSTDIR\piggy.exe"
  Delete "$INSTDIR\piggy-cli.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\NOTICE"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES.md"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
SectionEnd

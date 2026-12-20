{ Unit CommDlg von TPWA (PLAN.md, Etappe 61): die Standarddialoge aus
  comdlg32.dll wie in TPW und Delphi, nur bei den Zielen win32 und win64.
  Wie die Unit Windows nur die Unicode-Varianten (...W, Texte als
  PWideChar) und nur die klassische Win32-API (kein PrintDlgExW, das
  COM-Schnittstellen braucht). Records und Feldnamen wie im Windows-SDK
  (commdlg.h, cderr.h): commdlg.h packt seine Strukturen unter 32 Bit auf
  1 Byte (pshpack1.h), unter 64 Bit sind sie natuerlich ausgerichtet; daher
  $A1 unter WIN32 (Etappe 60). Die Hook-Prozeduren sind stdcall-Rueckrufe
  der obersten Ebene. }
unit CommDlg;

interface

uses Windows;

type
  { Hook-Prozeduren: alle mit derselben Signatur, Ergebnis UINT_PTR }
  TOFNHookProc = function(Wnd: HWND; Msg: UINT; wParam: WPARAM; lParam: LPARAM): UINT_PTR; stdcall;
  TCCHookProc = function(Wnd: HWND; Msg: UINT; wParam: WPARAM; lParam: LPARAM): UINT_PTR; stdcall;
  TCFHookProc = function(Wnd: HWND; Msg: UINT; wParam: WPARAM; lParam: LPARAM): UINT_PTR; stdcall;
  TPrintHookProc = function(Wnd: HWND; Msg: UINT; wParam: WPARAM; lParam: LPARAM): UINT_PTR; stdcall;
  TSetupHookProc = function(Wnd: HWND; Msg: UINT; wParam: WPARAM; lParam: LPARAM): UINT_PTR; stdcall;
  TFRHookProc = function(Wnd: HWND; Msg: UINT; wParam: WPARAM; lParam: LPARAM): UINT_PTR; stdcall;
  TPagePaintHook = function(Wnd: HWND; Msg: UINT; wParam: WPARAM; lParam: LPARAM): UINT_PTR; stdcall;
  TPageSetupHook = function(Wnd: HWND; Msg: UINT; wParam: WPARAM; lParam: LPARAM): UINT_PTR; stdcall;

{$IFDEF WIN32}
  {$A1}
{$ENDIF}
  { OPENFILENAMEW ab Windows 2000 (mit pvReserved, dwReserved, FlagsEx):
    88 Byte (win64: 152) }
  POpenFileNameW = ^TOpenFileNameW;
  TOpenFileNameW = record
    lStructSize: DWORD;
    hwndOwner: HWND;
    hInstance: HINST;
    lpstrFilter: PWideChar;
    lpstrCustomFilter: PWideChar;
    nMaxCustFilter: DWORD;
    nFilterIndex: DWORD;
    lpstrFile: PWideChar;
    nMaxFile: DWORD;
    lpstrFileTitle: PWideChar;
    nMaxFileTitle: DWORD;
    lpstrInitialDir: PWideChar;
    lpstrTitle: PWideChar;
    Flags: DWORD;
    nFileOffset: Word;
    nFileExtension: Word;
    lpstrDefExt: PWideChar;
    lCustData: LPARAM;
    lpfnHook: TOFNHookProc;
    lpTemplateName: PWideChar;
    pvReserved: Pointer;
    dwReserved: DWORD;
    FlagsEx: DWORD;
  end;

  { CHOOSECOLORW: 36 Byte (win64: 72); lpCustColors zeigt auf 16 Farben }
  PChooseColorW = ^TChooseColorW;
  TChooseColorW = record
    lStructSize: DWORD;
    hwndOwner: HWND;
    hInstance: HWND;
    rgbResult: COLORREF;
    lpCustColors: ^COLORREF;
    Flags: DWORD;
    lCustData: LPARAM;
    lpfnHook: TCCHookProc;
    lpTemplateName: PWideChar;
  end;

  { CHOOSEFONTW: 60 Byte (win64: 104) }
  PChooseFontW = ^TChooseFontW;
  TChooseFontW = record
    lStructSize: DWORD;
    hwndOwner: HWND;
    hDC: HDC;
    lpLogFont: PLogFontW;
    iPointSize: LongInt;
    Flags: DWORD;
    rgbColors: COLORREF;
    lCustData: LPARAM;
    lpfnHook: TCFHookProc;
    lpTemplateName: PWideChar;
    hInstance: HINST;
    lpszStyle: PWideChar;
    nFontType: Word;
    wReserved: Word;           { ___MISSING_ALIGNMENT__ im SDK }
    nSizeMin: LongInt;
    nSizeMax: LongInt;
  end;

  { PRINTDLGW: 66 Byte (win64: 120) }
  PPrintDlgW = ^TPrintDlgW;
  TPrintDlgW = record
    lStructSize: DWORD;
    hwndOwner: HWND;
    hDevMode: HGLOBAL;
    hDevNames: HGLOBAL;
    hDC: HDC;
    Flags: DWORD;
    nFromPage: Word;
    nToPage: Word;
    nMinPage: Word;
    nMaxPage: Word;
    nCopies: Word;
    hInstance: HINST;
    lCustData: LPARAM;
    lpfnPrintHook: TPrintHookProc;
    lpfnSetupHook: TSetupHookProc;
    lpPrintTemplateName: PWideChar;
    lpSetupTemplateName: PWideChar;
    hPrintTemplate: HGLOBAL;
    hSetupTemplate: HGLOBAL;
  end;

  { PAGESETUPDLGW: 84 Byte (win64: 128) }
  PPageSetupDlgW = ^TPageSetupDlgW;
  TPageSetupDlgW = record
    lStructSize: DWORD;
    hwndOwner: HWND;
    hDevMode: HGLOBAL;
    hDevNames: HGLOBAL;
    Flags: DWORD;
    ptPaperSize: TPoint;
    rtMinMargin: TRect;
    rtMargin: TRect;
    hInstance: HINST;
    lCustData: LPARAM;
    lpfnPageSetupHook: TPageSetupHook;
    lpfnPagePaintHook: TPagePaintHook;
    lpPageSetupTemplateName: PWideChar;
    hPageSetupTemplate: HGLOBAL;
  end;

  { FINDREPLACEW: 40 Byte (win64: 80); muss leben, solange der nicht-modale
    Dialog offen ist; wFindWhatLen/wReplaceWithLen in Byte }
  PFindReplaceW = ^TFindReplaceW;
  TFindReplaceW = record
    lStructSize: DWORD;
    hwndOwner: HWND;
    hInstance: HINST;
    Flags: DWORD;
    lpstrFindWhat: PWideChar;
    lpstrReplaceWith: PWideChar;
    wFindWhatLen: Word;
    wReplaceWithLen: Word;
    lCustData: LPARAM;
    lpfnHook: TFRHookProc;
    lpTemplateName: PWideChar;
  end;

  { DEVNAMES (hDevNames von PrintDlgW und PageSetupDlgW): Versaetze in
    WideChar ab dem Anfang des Blocks }
  PDevNames = ^TDevNames;
  TDevNames = record
    wDriverOffset: Word;
    wDeviceOffset: Word;
    wOutputOffset: Word;
    wDefault: Word;
  end;
  {$A+}

const
  { OPENFILENAMEW.Flags }
  OFN_READONLY = $00000001;
  OFN_OVERWRITEPROMPT = $00000002;
  OFN_HIDEREADONLY = $00000004;
  OFN_NOCHANGEDIR = $00000008;
  OFN_SHOWHELP = $00000010;
  OFN_ENABLEHOOK = $00000020;
  OFN_ENABLETEMPLATE = $00000040;
  OFN_ENABLETEMPLATEHANDLE = $00000080;
  OFN_NOVALIDATE = $00000100;
  OFN_ALLOWMULTISELECT = $00000200;
  OFN_EXTENSIONDIFFERENT = $00000400;
  OFN_PATHMUSTEXIST = $00000800;
  OFN_FILEMUSTEXIST = $00001000;
  OFN_CREATEPROMPT = $00002000;
  OFN_SHAREAWARE = $00004000;
  OFN_NOREADONLYRETURN = $00008000;
  OFN_NOTESTFILECREATE = $00010000;
  OFN_NONETWORKBUTTON = $00020000;
  OFN_NOLONGNAMES = $00040000;
  OFN_EXPLORER = $00080000;
  OFN_NODEREFERENCELINKS = $00100000;
  OFN_LONGNAMES = $00200000;
  OFN_ENABLEINCLUDENOTIFY = $00400000;
  OFN_ENABLESIZING = $00800000;
  OFN_DONTADDTORECENT = $02000000;
  OFN_FORCESHOWHIDDEN = $10000000;
  { OPENFILENAMEW.FlagsEx }
  OFN_EX_NOPLACESBAR = $00000001;
  { Rueckgabe des Hooks bei CDN_SHAREVIOLATION }
  OFN_SHAREFALLTHROUGH = 2;
  OFN_SHARENOWARN = 1;
  OFN_SHAREWARN = 0;

  { CHOOSECOLORW.Flags }
  CC_RGBINIT = $00000001;
  CC_FULLOPEN = $00000002;
  CC_PREVENTFULLOPEN = $00000004;
  CC_SHOWHELP = $00000008;
  CC_ENABLEHOOK = $00000010;
  CC_ENABLETEMPLATE = $00000020;
  CC_ENABLETEMPLATEHANDLE = $00000040;
  CC_SOLIDCOLOR = $00000080;
  CC_ANYCOLOR = $00000100;

  { CHOOSEFONTW.Flags }
  CF_SCREENFONTS = $00000001;
  CF_PRINTERFONTS = $00000002;
  CF_BOTH = $00000003;
  CF_SHOWHELP = $00000004;
  CF_ENABLEHOOK = $00000008;
  CF_ENABLETEMPLATE = $00000010;
  CF_ENABLETEMPLATEHANDLE = $00000020;
  CF_INITTOLOGFONTSTRUCT = $00000040;
  CF_USESTYLE = $00000080;
  CF_EFFECTS = $00000100;
  CF_APPLY = $00000200;
  CF_ANSIONLY = $00000400;
  CF_SCRIPTSONLY = $00000400;
  CF_NOVECTORFONTS = $00000800;
  CF_NOOEMFONTS = $00000800;
  CF_NOSIMULATIONS = $00001000;
  CF_LIMITSIZE = $00002000;
  CF_FIXEDPITCHONLY = $00004000;
  CF_WYSIWYG = $00008000;
  CF_FORCEFONTEXIST = $00010000;
  CF_SCALABLEONLY = $00020000;
  CF_TTONLY = $00040000;
  CF_NOFACESEL = $00080000;
  CF_NOSTYLESEL = $00100000;
  CF_NOSIZESEL = $00200000;
  CF_SELECTSCRIPT = $00400000;
  CF_NOSCRIPTSEL = $00800000;
  CF_NOVERTFONTS = $01000000;
  CF_INACTIVEFONTS = $02000000;
  { CHOOSEFONTW.nFontType }
  SIMULATED_FONTTYPE = $8000;
  PRINTER_FONTTYPE = $4000;
  SCREEN_FONTTYPE = $2000;
  BOLD_FONTTYPE = $0100;
  ITALIC_FONTTYPE = $0200;
  REGULAR_FONTTYPE = $0400;
  { Nachrichten an den Schrift-Dialog }
  WM_CHOOSEFONT_GETLOGFONT = WM_USER + 1;
  WM_CHOOSEFONT_SETLOGFONT = WM_USER + 101;
  WM_CHOOSEFONT_SETFLAGS = WM_USER + 102;

  { PRINTDLGW.Flags }
  PD_ALLPAGES = $00000000;
  PD_SELECTION = $00000001;
  PD_PAGENUMS = $00000002;
  PD_NOSELECTION = $00000004;
  PD_NOPAGENUMS = $00000008;
  PD_COLLATE = $00000010;
  PD_PRINTTOFILE = $00000020;
  PD_PRINTSETUP = $00000040;
  PD_NOWARNING = $00000080;
  PD_RETURNDC = $00000100;
  PD_RETURNIC = $00000200;
  PD_RETURNDEFAULT = $00000400;
  PD_SHOWHELP = $00000800;
  PD_ENABLEPRINTHOOK = $00001000;
  PD_ENABLESETUPHOOK = $00002000;
  PD_ENABLEPRINTTEMPLATE = $00004000;
  PD_ENABLESETUPTEMPLATE = $00008000;
  PD_ENABLEPRINTTEMPLATEHANDLE = $00010000;
  PD_ENABLESETUPTEMPLATEHANDLE = $00020000;
  PD_USEDEVMODECOPIES = $00040000;
  PD_USEDEVMODECOPIESANDCOLLATE = $00040000;
  PD_DISABLEPRINTTOFILE = $00080000;
  PD_HIDEPRINTTOFILE = $00100000;
  PD_NONETWORKBUTTON = $00200000;
  PD_CURRENTPAGE = $00400000;
  PD_NOCURRENTPAGE = $00800000;
  PD_EXCLUSIONFLAGS = $01000000;
  PD_USELARGETEMPLATE = $10000000;
  { TDevNames.wDefault }
  DN_DEFAULTPRN = $0001;

  { PAGESETUPDLGW.Flags }
  PSD_DEFAULTMINMARGINS = $00000000;
  PSD_INWININIINTLMEASURE = $00000000;
  PSD_MINMARGINS = $00000001;
  PSD_MARGINS = $00000002;
  PSD_INTHOUSANDTHSOFINCHES = $00000004;
  PSD_INHUNDREDTHSOFMILLIMETERS = $00000008;
  PSD_DISABLEMARGINS = $00000010;
  PSD_DISABLEPRINTER = $00000020;
  PSD_NOWARNING = $00000080;
  PSD_DISABLEORIENTATION = $00000100;
  PSD_DISABLEPAPER = $00000200;
  PSD_RETURNDEFAULT = $00000400;
  PSD_SHOWHELP = $00000800;
  PSD_ENABLEPAGESETUPHOOK = $00002000;
  PSD_ENABLEPAGESETUPTEMPLATE = $00008000;
  PSD_ENABLEPAGESETUPTEMPLATEHANDLE = $00020000;
  PSD_ENABLEPAGEPAINTHOOK = $00040000;
  PSD_DISABLEPAGEPAINTING = $00080000;
  PSD_NONETWORKBUTTON = $00200000;

  { FINDREPLACEW.Flags }
  FR_DOWN = $00000001;
  FR_WHOLEWORD = $00000002;
  FR_MATCHCASE = $00000004;
  FR_FINDNEXT = $00000008;
  FR_REPLACE = $00000010;
  FR_REPLACEALL = $00000020;
  FR_DIALOGTERM = $00000040;
  FR_SHOWHELP = $00000080;
  FR_ENABLEHOOK = $00000100;
  FR_ENABLETEMPLATE = $00000200;
  FR_NOUPDOWN = $00000400;
  FR_NOMATCHCASE = $00000800;
  FR_NOWHOLEWORD = $00001000;
  FR_ENABLETEMPLATEHANDLE = $00002000;
  FR_HIDEUPDOWN = $00004000;
  FR_HIDEMATCHCASE = $00008000;
  FR_HIDEWHOLEWORD = $00010000;
  FR_RAW = $00020000;
  FR_MATCHDIAC = $20000000;
  FR_MATCHKASHIDA = $40000000;
  FR_MATCHALEFHAMZA = $80000000;

  { Fehler von CommDlgExtendedError (cderr.h) }
  CDERR_DIALOGFAILURE = $FFFF;
  CDERR_GENERALCODES = $0000;
  CDERR_STRUCTSIZE = $0001;
  CDERR_INITIALIZATION = $0002;
  CDERR_NOTEMPLATE = $0003;
  CDERR_NOHINSTANCE = $0004;
  CDERR_LOADSTRFAILURE = $0005;
  CDERR_FINDRESFAILURE = $0006;
  CDERR_LOADRESFAILURE = $0007;
  CDERR_LOCKRESFAILURE = $0008;
  CDERR_MEMALLOCFAILURE = $0009;
  CDERR_MEMLOCKFAILURE = $000A;
  CDERR_NOHOOK = $000B;
  CDERR_REGISTERMSGFAIL = $000C;
  PDERR_PRINTERCODES = $1000;
  PDERR_SETUPFAILURE = $1001;
  PDERR_PARSEFAILURE = $1002;
  PDERR_RETDEFFAILURE = $1003;
  PDERR_LOADDRVFAILURE = $1004;
  PDERR_GETDEVMODEFAIL = $1005;
  PDERR_INITFAILURE = $1006;
  PDERR_NODEVICES = $1007;
  PDERR_NODEFAULTPRN = $1008;
  PDERR_DNDMMISMATCH = $1009;
  PDERR_CREATEICFAILURE = $100A;
  PDERR_PRINTERNOTFOUND = $100B;
  PDERR_DEFAULTDIFFERENT = $100C;
  CFERR_CHOOSEFONTCODES = $2000;
  CFERR_NOFONTS = $2001;
  CFERR_MAXLESSTHANMIN = $2002;
  FNERR_FILENAMECODES = $3000;
  FNERR_SUBCLASSFAILURE = $3001;
  FNERR_INVALIDFILENAME = $3002;
  FNERR_BUFFERTOOSMALL = $3003;
  FRERR_FINDREPLACECODES = $4000;
  FRERR_BUFFERLENGTHZERO = $4001;
  CCERR_CHOOSECOLORCODES = $5000;

  { Namen der Nachrichten fuer RegisterWindowMessageW }
  LBSELCHSTRINGW = 'commdlg_LBSelChangedNotify';
  SHAREVISTRINGW = 'commdlg_ShareViolation';
  FILEOKSTRINGW = 'commdlg_FileNameOK';
  COLOROKSTRINGW = 'commdlg_ColorOK';
  SETRGBSTRINGW = 'commdlg_SetRGBColor';
  HELPMSGSTRINGW = 'commdlg_help';
  FINDMSGSTRINGW = 'commdlg_FindReplace';

function GetOpenFileNameW(var OpenFile: TOpenFileNameW): BOOL; stdcall;
  external 'comdlg32.dll' name 'GetOpenFileNameW';
function GetSaveFileNameW(var OpenFile: TOpenFileNameW): BOOL; stdcall;
  external 'comdlg32.dll' name 'GetSaveFileNameW';
{ Ergebnis 0, sonst die noetige Laenge in WideChar bzw. < 0 bei Fehler }
function GetFileTitleW(FileName, Title: PWideChar; TitleSize: Word): SmallInt; stdcall;
  external 'comdlg32.dll' name 'GetFileTitleW';
function ChooseColorW(var CC: TChooseColorW): BOOL; stdcall; external 'comdlg32.dll' name 'ChooseColorW';
function ChooseFontW(var ChooseFont: TChooseFontW): BOOL; stdcall; external 'comdlg32.dll' name 'ChooseFontW';
function PrintDlgW(var PrintDlg: TPrintDlgW): BOOL; stdcall; external 'comdlg32.dll' name 'PrintDlgW';
function PageSetupDlgW(var PageSetupDlg: TPageSetupDlgW): BOOL; stdcall;
  external 'comdlg32.dll' name 'PageSetupDlgW';
{ nicht-modal: Ergebnis ist das Fenster des Dialogs (0 bei Fehler); die
  Nachrichtenschleife reicht seine Nachrichten mit IsDialogMessageW weiter }
function FindTextW(var FindReplace: TFindReplaceW): HWND; stdcall; external 'comdlg32.dll' name 'FindTextW';
function ReplaceTextW(var FindReplace: TFindReplaceW): HWND; stdcall;
  external 'comdlg32.dll' name 'ReplaceTextW';
function CommDlgExtendedError: DWORD; stdcall; external 'comdlg32.dll' name 'CommDlgExtendedError';

implementation

end.

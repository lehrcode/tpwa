{ Teil von system.pas (Windows, Etappe 39): Vectored Exception Handler.
  Eingebunden mit $I, damit die Zeilen der uebrigen Laufzeit gleich bleiben.
  Eine Ausnahme, deren Adresse im eigenen Code (.text) liegt, wird sofort
  zum Laufzeitfehler (ExceptionFilter): Windows muss dafuer nicht abwickeln,
  und Ausnahmen in Rueckrufen aus dem Kernel (WM_PAINT …), die 64-Bit-
  Windows 7 sonst verschluckt, kommen trotzdem an. Ausnahmen in fremdem
  Code gehen weiter (EXCEPTION_CONTINUE_SEARCH): DLLs fangen manche selbst
  ab; was niemand faengt, landet im Filter fuer unbehandelte Ausnahmen. }
type
  TAddVectoredHandler = function(First: LongWord; Handler: TExceptionFilter): Cardinal; stdcall;
  TSetStackGuarantee = function(var Size: LongWord): LongInt; stdcall;
  PWord = ^Word;

var
  TextStart, TextEnd: Cardinal;   { eigener Code: [TextStart, TextEnd) }

function VectoredHandler(Info: Cardinal): LongInt; stdcall;
var
  Rec, Addr: Cardinal;
begin
  VectoredHandler := 0;   { EXCEPTION_CONTINUE_SEARCH }
  Rec := PCardinal(Ptr(0, Info))^;
  { nur Fehler (Schweregrad 3), keine Hinweise wie DBG_PRINTEXCEPTION }
  if (PLongWord(Ptr(0, Rec))^ and $C0000000) <> $C0000000 then
    Exit;
  Addr := PCardinal(Ptr(0, Rec + 8 + SizeOf(Pointer)))^;   { ExceptionAddress }
  if (Addr >= TextStart) and (Addr < TextEnd) then
    VectoredHandler := ExceptionFilter(Info)   { kehrt nicht zurueck }
end;

{ Abschnitt mit Code aus den PE-Kopfzeilen des Programms, Handler
  anmelden. Beide Funktionen ueber GetProcAddress: AddVectoredExceptionHandler
  gibt es ab Windows XP, SetThreadStackGuarantee ab Vista bzw. XP x64
  (das Ziel win32 laeuft ab Windows 2000). SetThreadStackGuarantee laesst
  nach einem Stapelueberlauf 32 KB fuer Handler und Meldung. }
procedure InitVectored;
var
  Nt, Sec: Cardinal;
  I, N: LongInt;
  Kernel, F: Cardinal;
  Guarantee: LongWord;
  Buf: array[0..15] of WideChar;
begin
  Nt := HInstance + PLongWord(Ptr(0, HInstance + $3C))^;
  N := PWord(Ptr(0, Nt + 6))^;
  Sec := Nt + 24 + PWord(Ptr(0, Nt + 20))^;
  for I := 1 to N do
  begin
    if (PLongWord(Ptr(0, Sec + 36))^ and $20) <> 0 then   { IMAGE_SCN_CNT_CODE }
    begin
      TextStart := HInstance + PLongWord(Ptr(0, Sec + 12))^;
      TextEnd := TextStart + PLongWord(Ptr(0, Sec + 8))^
    end;
    Sec := Sec + 40
  end;
  Kernel := GetModuleHandleW(Cardinal(StringToWideChar('kernel32.dll', Buf, 16)));
  F := GetProcAddress(Kernel, 'AddVectoredExceptionHandler');
  if (F <> 0) and (TextEnd > TextStart) then
    if TAddVectoredHandler(Ptr(0, F))(1, VectoredHandler) = 0 then;
  F := GetProcAddress(Kernel, 'SetThreadStackGuarantee');
  if F <> 0 then
  begin
    Guarantee := 32768;
    if TSetStackGuarantee(Ptr(0, F))(Guarantee) = 0 then;
  end
end;

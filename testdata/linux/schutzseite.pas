program Schutzseite;
(* Nach einem Stapelüberlauf (202) läuft die Exit-Prozedur ohne Prüfung im
   Rest des Stapels; rekursiert sie weiter, trifft sie die Schutzseite unter
   dem Stapel. Das Signal meldet dann Runtime error 202 (nur die Meldung,
   wie der Ausnahmefilter unter Windows). *)
{$M 65536}

procedure Rek(N: LongInt);
var
  F: array[0..255] of LongInt;
begin
  { beides auf einer Zeile: ob zuerst das Schreiben in F oder der Aufruf
    (Ruecksprungadresse, Argument unter linux32) die Schutzseite trifft,
    haengt von der Lage der Frames ab }
  F[N and 255] := N; Rek(N + 1);
  if F[0] = 1 then
    WriteLn
end;

procedure Ende;
begin
  WriteLn('Exit-Prozedur, ExitCode ', ExitCode);
  Rek(0)
end;

begin
  ExitProc := @Ende;
  Rek(0)
end.

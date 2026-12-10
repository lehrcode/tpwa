program Breit;
{ ReadKey mit WideChar liefert ein ganzes UTF-8-Zeichen (Etappe 44):
  Zuweisung, Wertparameter und Vergleich. }
uses Crt;
var
  W: WideChar;
  C: Char;

procedure Zeige(X: WideChar);
begin
  WriteLn('Parameter: ', X, ' ', Ord(X))
end;

begin
  W := ReadKey;                { a }
  WriteLn(W, ' ', Ord(W));
  W := ReadKey;                { ae }
  WriteLn(W, ' ', Ord(W));
  W := ReadKey;                { Euro }
  WriteLn(W, ' ', Ord(W));
  W := ReadKey;                { $00: #0, danach #3 }
  WriteLn(Ord(W));
  W := ReadKey;
  WriteLn(Ord(W));
  W := ReadKey;                { $00: #0, der Scancode ueber Char }
  C := ReadKey;
  WriteLn(Ord(W), ' ', Ord(C));
  W := ReadKey;                { ungueltig }
  WriteLn(Ord(W));
  W := ReadKey;                { Emoji ab U+10000 }
  WriteLn(Ord(W));
  C := ReadKey;                { oe: erstes Byte als Char }
  W := ReadKey;                { Rest verworfen, naechste Taste x }
  WriteLn(Ord(C), ' ', W);
  Zeige(ReadKey);              { ue }
  W := 'ß';
  if ReadKey = W then          { ss }
    WriteLn('gleich')
  else
    WriteLn('ungleich');
  if ReadKey = 'é' then        { Literal mit einem Zeichen }
    WriteLn('Literal')
  else
    WriteLn('kein Literal');
  W := ReadKey;                { $7F wird #8 }
  WriteLn(Ord(W));
  W := ReadKey;                { Dateiende }
  WriteLn(Ord(W))
end.

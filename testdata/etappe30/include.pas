(* Etappe 30: {$INCLUDE} als lange Form von {$I}, Namen in Hochkommas *)
program IncludeLang;

{$INCLUDE teil}

begin
  Teil;
{$include 'mit leer.inc'}
  {$I-}
  {$IFOPT I-}
  WriteLn('{$I-} bleibt der Schalter');
  {$ENDIF}
  {$I+}
end.

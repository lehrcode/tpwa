{ Unter wasip1 gibt es keine Laufwerke: DiskFree und DiskSize liefern wie
  TP bei einem ungueltigen Laufwerk -1 }
program DiskFreeWasi;

uses Dos;

begin
  WriteLn(DiskFree(0), ' ', DiskSize(0));
  WriteLn(DiskFree(3), ' ', DiskSize(3))
end.

package goheadless

import (
 "encoding/binary"
 "testing"
)

func TestFontContainer(t *testing.T) {
 data:=make([]byte,32)
 copy(data,"OTTO")
 binary.BigEndian.PutUint16(data[4:6],1)
 copy(data[12:16],"head")
 binary.BigEndian.PutUint32(data[20:24],28)
 binary.BigEndian.PutUint32(data[24:28],4)
 copy(data[28:],"test")
 f,err:=ParseFontContainer(data);if err!=nil{t.Fatal(err)}
 data[28]='X'
 table,ok:=f.Table("head");if !ok||string(table)!="test"{t.Fatalf("table=%q",table)}
 table[0]='Y'
 table,_=f.Table("head");if string(table)!="test"{t.Fatal("table aliases font")}
 if _,ok:=f.Table("missing");ok{t.Fatal("unexpected table")}
 for _,bad:=range [][]byte{nil,[]byte("wOFF00000000"),data[:20]} {
  if _,err:=ParseFontContainer(bad);err==nil{t.Fatal("accepted invalid font")}
 }
 binary.BigEndian.PutUint32(data[20:24],31)
 if _,err:=ParseFontContainer(data);err==nil{t.Fatal("accepted out-of-bounds table")}
}

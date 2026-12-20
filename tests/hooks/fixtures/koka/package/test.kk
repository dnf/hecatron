import add

fun main()
  val sum = add(2, 3)
  if sum != 5 then throw("expected 2 + 3 = 5, got " ++ sum.show)
  println("add: 1 check passed")

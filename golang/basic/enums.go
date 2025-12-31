package main



//Weapon


type WeaponType int

const (
	Axe WeaponType=1
	Sword WeaponType=2
	Wooden WeaponType=3
	Knife WeaponType=4
)


// or 

// const (
// 	Axe WeaponType=iota //increment every thing from 1 to ...
// 	Sword 
// 	Wooden 
// 	Knife 
// )
func getDamage(weaponType WeaponType)int{
	switch weaponType{
	case Axe:
		return 100
	case Sword:
		return 90
	case Wooden:
		return 1

	default:
		panic("weapon does not exists")   //program stop print stacktrace
	}


}



func enums(){
// fmt.Println("damage of the given weapon:",getDamage("Knife"))

}
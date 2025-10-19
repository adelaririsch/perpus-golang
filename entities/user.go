package entities

type User struct {
    Id          int    `db:"id"`
    NamaLengkap string `db:"nama_lengkap"`
    Email       string `db:"email"`
    Username    string `db:"username"`
    Password    string `db:"password"`
}

package usecase

import(
    "context"
    "fmt"
    "errors"
    "e-vendas/internal/domain"
    "e-vendas/internal/security"
)

var(
    ErrInvalidCredentials = errors.New("email ou senha invalidos")
    ErrInactiveUser = errors.New("usuario invativo")
)

type LoginUseCase struct{
    repository domain.LoginRepository
    secretKey []byte
}

func NewLoginUseCase(repository domain.LoginRepository, secretKey []byte) *LoginUseCase{
    return &LoginUseCase{
        repository: repository,
        secretKey: secretKey,
    }
}

func(us *LoginUseCase)Login(ctx context.Context, email, password string)(domain.User, string,error){
   user, err := us.repository.Login(ctx, email)
   if err != nil{
       if errors.Is(err, domain.ErrNotFound){
           return domain.User{}, "", ErrInvalidCredentials
       }
       return domain.User{}, "", fmt.Errorf("buscar usuário para login: %w", err)
   }

   err = security.CheckPassword(user.PasswordHash, password)
   if err != nil{
       return domain.User{}, "", ErrInvalidCredentials
   }
   if !user.Active{
       return domain.User{}, "", ErrInactiveUser
   }

   token, err := security.GenerationToken(user.ID, us.secretKey)
   if err != nil{
       return domain.User{}, "", fmt.Errorf("gerar token: %w", err)
   }

   return user, token, nil
}

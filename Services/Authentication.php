<?php

namespace Folego\Services;


use function mb_strtolower;
use function trim;

use SensitiveParameter;

use Bootgly\ADI\Databases\SQL;
use Bootgly\ADI\Validation;
use Bootgly\ADI\Validators\Confirmed;
use Bootgly\ADI\Validators\Email;
use Bootgly\ADI\Validators\Length;
use Bootgly\ADI\Validators\Regex;
use Bootgly\ADI\Validators\Required;
use Bootgly\API\Security\Password;
use Bootgly\API\Security\Users as Credentials;
use Folego\Models\User;
use Folego\Repositories\Users;
use Folego\Services\Failures\Duplicate;
use Folego\Services\Failures\Invalid;
use Folego\Services\Failures\Unauthorized;


/**
 * Account registration and sign-in rules — knows nothing about HTTP.
 *
 * Credentials go through the framework store (`Security\Users`: argon2id,
 * uniform timing on unknown e-mails, rehash-on-verify); the profile goes
 * through the `Users` repository.
 */
class Authentication
{
   // * Config
   public private(set) Credentials $Credentials;
   public private(set) Users $Users;


   public function __construct (SQL $Database, null|Credentials $Credentials = null, null|Users $Users = null)
   {
      // * Config
      $this->Credentials = $Credentials ?? new Credentials($Database, new Password);
      $this->Users = $Users ?? new Users($Database);
   }

   /**
    * Create an account.
    *
    * @throws Invalid When a field breaks a rule.
    * @throws Duplicate When the e-mail is already registered.
    */
   public function register (
      string $name,
      string $email,
      #[SensitiveParameter] string $password,
      #[SensitiveParameter] string $confirmation
   ): User
   {
      // ! Normalize
      $name = trim($name);
      $email = $this->normalize($email);

      // ? Rules
      $Validation = new Validation(
         source: [
            'name' => $name,
            'email' => $email,
            'password' => $password,
            'password_confirmation' => $confirmation
         ],
         rules: [
            'name' => [
               new Required('Informe seu nome.'),
               new Length(maximum: 120, message: 'O nome deve ter no máximo 120 caracteres.')
            ],
            'email' => [
               new Required('Informe um e-mail válido.'),
               new Email('Informe um e-mail válido.')
            ],
            'password' => [
               new Required('A senha deve ter pelo menos 8 caracteres.'),
               // ! Regex length gate — Minimum() reads numeric-only strings as numbers
               new Regex('/\A.{8,}\z/su', 'A senha deve ter pelo menos 8 caracteres.'),
               new Confirmed(message: 'A confirmação não confere com a senha.')
            ]
         ]
      );
      if ($Validation->valid === false) {
         throw new Invalid($Validation->errors);
      }

      // @ Enroll — the unique e-mail index is the only duplicate gate
      $id = $this->Credentials->enroll($email, $password);
      if ($id === null) {
         throw new Duplicate('Este e-mail já está cadastrado.');
      }

      // @ Profile
      $this->Users->name((int) $id, $name);

      // :
      return $this->Users->find((int) $id)
         ?? throw new Unauthorized('Conta não encontrada após o cadastro.');
   }

   /**
    * Verify e-mail + password.
    *
    * @throws Invalid When a field is missing.
    * @throws Unauthorized On any credential mismatch — one uniform failure.
    */
   public function login (string $email, #[SensitiveParameter] string $password): User
   {
      $email = $this->normalize($email);

      // ? Rules
      $Validation = new Validation(
         source: ['email' => $email, 'password' => $password],
         rules: [
            'email' => [new Required('Informe seu e-mail.')],
            'password' => [new Required('Informe sua senha.')]
         ]
      );
      if ($Validation->valid === false) {
         throw new Invalid($Validation->errors);
      }

      // @ Uniform timing on unknown e-mails (decoy verify inside the store)
      $Identity = $this->Credentials->verify($email, $password);
      $User = $Identity === null ? null : $this->Users->find((int) $Identity->id);

      // ?
      if ($User === null) {
         throw new Unauthorized('E-mail ou senha inválidos.');
      }

      // :
      return $User;
   }

   /**
    * Resolve the account behind a session identity — null when it is gone.
    */
   public function find (int $id): null|User
   {
      // ?
      if ($id <= 0) {
         return null;
      }

      // :
      return $this->Users->find($id);
   }

   // ---

   /**
    * One canonical e-mail form: trimmed, lowercase.
    */
   private function normalize (string $email): string
   {
      // :
      return mb_strtolower(trim($email));
   }
}

package seeds

func RunAll(seeders ...Seeder) error {
    for _, s := range seeders {
        if err := s.Run(); err != nil {
            return err
        }
    }
    return nil
}

